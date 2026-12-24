package main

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

func runServer(colsText, rowsText string) error {
	cols, err := strconv.Atoi(colsText)
	if err != nil {
		return err
	}
	rows, err := strconv.Atoi(rowsText)
	if err != nil {
		return err
	}
	dir, err := dataDir()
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

	a, err := newApp(cols, rows)
	if err != nil {
		return err
	}
	os.Remove(socketPath(dir)) // 지난 서버가 갑자기 죽었으면 남아 있을 수 있다. 잠금을 얻었으니 쓰는 곳은 없다.
	listener, err := net.Listen("unix", socketPath(dir))
	if err != nil {
		return fmt.Errorf("접속 통로를 열지 못했어요: %w", err)
	}
	defer listener.Close()

	joined, left := make(chan *link), make(chan *link)
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go listen(newLink(conn), a, joined, left)
		}
	}()
	serve(a, joined, left)
	return nil
}

// listen은 화면 담당 하나가 보내는 창 크기와 키 입력을 받는다.
func listen(client *link, a *app, joined, left chan<- *link) {
	keys := keyboard{app: a}
	hasJoined := false
	for {
		var r request
		if client.decoder.Decode(&r) != nil {
			break // 창이 닫혔거나 연결을 끊었다
		}
		if r.Cols > 0 {
			a.resize(r.Cols, r.Rows)
			if !hasJoined {
				hasJoined = true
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
func serve(a *app, joined, left <-chan *link) {
	stopped := make(chan os.Signal, 1)
	signal.Notify(stopped, os.Interrupt, syscall.SIGTERM)

	var client *link // 지금 화면을 보고 있는 창. 없으면 nil이고, 셸들은 그래도 계속 돈다.
	goodbye := func(text string) {
		if client != nil {
			client.send(reply{Goodbye: text}, clientTimeout)
			client.Close()
			client = nil
		}
	}
	draw := func() {
		if client != nil && client.send(reply{Draw: a.frame()}, clientTimeout) != nil {
			client.Close()
			client = nil
		}
	}

	quiet := time.NewTimer(cvt.SyncTimeout)
	for {
		select {
		case c := <-joined:
			goodbye(takeText)
			client = c
			a.redraw()
		case c := <-left:
			if c == client {
				client = nil
			}
		case <-a.changed:
			draw()
			quiet.Reset(cvt.SyncTimeout)
			time.Sleep(drawInterval)
		case <-quiet.C:
			// 프로그램이 화면을 그리다 말고 죽으면 화면 표가 잠시 옛 모습을 보여 준다.
			// 조용해진 뒤에 한 번 더 그려서 마지막 모습을 맞춘다.
			draw()
		case <-a.leave:
			goodbye(leftText)
		case <-a.done:
			goodbye(doneText)
			return
		case <-stopped:
			goodbye(stopText)
			return
		}
	}
}
