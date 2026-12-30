// Package server는 뒤에서 계속 돌면서 칸들을 갖고 있다. 화면 담당이 보낸 키를 칸에 나눠 주고,
// 칸들을 한 화면으로 합쳐서 돌려보낸다.
//
//	server.go  화면 담당의 접속을 받고 그림을 보낸다
//	app.go     키 입력을 칸에 나눠 주고, 보고 있는 탭의 칸들을 한 화면으로 합쳐 그린다
//	tab.go     탭과 칸을 만들고, 없애고, 제자리에 놓는다
//	layout.go  서버가 꺼져도 되살릴 수 있게 배치를 적어 둔다
//	mouse.go   마우스로 고르고, 올려 보고, 옮겨 간다
//	search.go  검색 화면
//	help.go    단축키 화면
//	desktop.go 데스크톱 앱에 칸마다 따로 보낸다
package server

import (
	"fmt"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"charm.land/cvt"

	"exgo/internal/message"
)

const (
	// 출력이 아무리 쏟아져도 1초에 60번까지만 그린다.
	drawInterval = time.Second / 60
	// 화면 담당이 이만큼 그림을 받지 않으면 연결을 끊는다. 멈춘 창 하나 때문에 서버가 멈추면 안 된다.
	clientTimeout = 5 * time.Second
)

const (
	leftText = "화면만 닫았어요. 셸은 뒤에서 계속 돌아가요. 같은 명령을 다시 실행하면 이어서 볼 수 있어요.\n"
	doneText = "모든 셸이 끝나서 서버도 종료했어요.\n"
	stopText = "서버가 종료됐어요.\n"
	takeText = "다른 창에서 접속해서, 이 창은 연결을 끊었어요.\n"
)

// Run은 모든 셸이 끝날 때까지 서버로 일한다. 이미 돌고 있는 서버가 있으면 바로 물러난다.
func Run(colsText, rowsText string) error {
	cols, err := strconv.Atoi(colsText)
	if err != nil {
		return err
	}
	rows, err := strconv.Atoi(rowsText)
	if err != nil {
		return err
	}
	dir, err := message.DataDir()
	if err != nil {
		return err
	}

	// 서버는 하나만 돈다. 잠금은 서버가 갑자기 죽어도 저절로 풀린다.
	lock, err := os.OpenFile(filepath.Join(dir, "server.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		if err == syscall.EWOULDBLOCK {
			return nil // 다른 서버가 이미 돌고 있다
		}
		return err
	}

	a, err := newApp(dir, cols, rows)
	if err != nil {
		return err
	}
	if a.unavailable != nil {
		fmt.Fprintln(os.Stderr, "기록하지 않고 켰어요:", a.unavailable) // server.log에 남는다
	}
	os.Remove(message.SocketPath(dir)) // 지난 서버가 갑자기 죽었으면 남아 있을 수 있다. 잠금을 얻었으니 쓰는 곳은 없다.
	listener, err := net.Listen("unix", message.SocketPath(dir))
	if err != nil {
		return fmt.Errorf("접속 통로를 열지 못했어요: %w", err)
	}
	defer listener.Close()

	joined, left := make(chan *message.Link), make(chan *message.Link)
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go listen(message.NewLink(conn), a, joined, left)
		}
	}()
	serve(a, joined, left)
	return nil
}

// listen은 화면 담당 하나가 보내는 창 크기와 키 입력을 받는다. Claude의 훅이 보내는 소식도 여기로 온다.
func listen(client *message.Link, a *app, joined, left chan<- *message.Link) {
	keys := keyboard{app: a}
	desk := desk{app: a}
	hasJoined := false
	for {
		var r message.Request
		if client.Receive(&r) != nil {
			break // 창이 닫혔거나 연결을 끊었다
		}
		if r.Claude != nil {
			a.hearClaude(r.Claude)
			client.Send(message.Reply{}, clientTimeout)
			continue
		}
		if r.Action != nil {
			if !hasJoined {
				hasJoined, client.Desktop = true, true
				a.greet()
				joined <- client
			}
			if reply := desk.do(*r.Action); reply != nil {
				client.Send(message.Reply{Update: reply}, clientTimeout)
			}
			continue
		}
		if r.Cols > 0 {
			a.resize(r.Cols, r.Rows)
			if !hasJoined {
				hasJoined = true
				a.greet()
				joined <- client
			}
		}
		keys.press(r.Keys)
	}
	client.Close()
	if hasJoined {
		left <- client
	}
}

// serve는 모든 셸이 끝날 때까지, 접속해 있는 화면 담당에게 그림을 보낸다.
func serve(a *app, joined, left <-chan *message.Link) {
	stopped := make(chan os.Signal, 1)
	signal.Notify(stopped, os.Interrupt, syscall.SIGTERM)

	var client *message.Link // 지금 화면을 보고 있는 창. 없으면 nil이고, 셸들은 그래도 계속 돈다.
	goodbye := func(text string) {
		if client != nil {
			client.Send(message.Reply{Goodbye: text, Done: text == doneText}, clientTimeout)
			client.Close()
			client = nil
		}
	}
	draw := func(quiet bool) {
		if client == nil {
			return
		}
		var r message.Reply
		if client.Desktop {
			if r.Update = a.update(quiet); r.Update == nil {
				return
			}
		} else {
			r.Draw = a.frame()
		}
		if client.Send(r, clientTimeout) != nil {
			client.Close()
			client = nil
		}
	}

	quiet := time.NewTimer(cvt.SyncTimeout)
	saving, waiting := time.NewTimer(layoutDelay), true // 바뀐 배치를 곧 적어 둔다
	for {
		select {
		case c := <-joined:
			goodbye(takeText)
			client = c
			a.join(c.Desktop)
		case c := <-left:
			if c == client {
				client = nil
			}
		case <-a.changed:
			draw(false)
			quiet.Reset(cvt.SyncTimeout)
			if !waiting { // 출력이 끊이지 않아도 미뤄지지 않게, 기다리는 중이면 다시 맞추지 않는다
				saving.Reset(layoutDelay)
				waiting = true
			}
			time.Sleep(drawInterval)
		case <-quiet.C:
			// 프로그램이 화면을 그리다 말고 죽으면 화면 표가 잠시 옛 모습을 보여 준다.
			// 조용해진 뒤에 한 번 더 그려서 마지막 모습을 맞춘다.
			draw(true)
		case <-saving.C:
			waiting = false
			a.saveLayout()
		case <-a.leave:
			goodbye(leftText)
		case <-a.done:
			a.forgetLayout()
			goodbye(doneText)
			return
		case <-stopped: // 컴퓨터를 끄는 중일 수 있다. 적어 둔 배치는 다음에 되살리게 남긴다.
			goodbye(stopText)
			return
		}
	}
}
