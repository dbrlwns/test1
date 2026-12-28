// Package client는 화면 담당이다. 내 터미널 창에서 돌면서 키 입력을 서버에 보내고,
// 서버가 보낸 그림을 보여 준다.
package client

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/charmbracelet/x/ansi"
	"golang.org/x/term"

	"exgo/internal/message"
)

// Run은 서버에 접속해서, 창을 닫거나 서버가 끝날 때까지 화면을 보여 준다.
func Run() error {
	if os.Getenv(message.InsideKey) != "" {
		return errors.New("이미 이 프로그램의 칸 안이에요. 새 터미널 창에서 실행해 주세요")
	}
	stdin := int(os.Stdin.Fd())
	if !term.IsTerminal(stdin) {
		return errors.New("터미널 안에서 실행해 주세요")
	}
	cols, rows, err := term.GetSize(stdin)
	if err != nil {
		return err
	}
	dir, err := message.DataDir()
	if err != nil {
		return err
	}
	conn, err := connect(dir, cols, rows)
	if err != nil {
		return err
	}
	defer conn.Close()

	goodbye, err := show(message.NewLink(conn), stdin)
	if err != nil {
		return fmt.Errorf("%w (자세한 내용: %s)", err, message.LogPath(dir))
	}
	fmt.Print(goodbye)
	return nil
}

// connect는 서버에 접속한다. 돌고 있는 서버가 없으면 새로 띄운다.
func connect(dir string, cols, rows int) (net.Conn, error) {
	if conn, err := net.Dial("unix", message.SocketPath(dir)); err == nil {
		return conn, nil
	}
	exited, err := startServer(dir, cols, rows)
	if err != nil {
		return nil, err
	}
	for range 200 {
		time.Sleep(50 * time.Millisecond)
		if conn, err := net.Dial("unix", message.SocketPath(dir)); err == nil {
			return conn, nil
		}
		select {
		case err := <-exited:
			if err != nil {
				reason, _ := os.ReadFile(message.LogPath(dir))
				return nil, fmt.Errorf("서버를 띄우지 못했어요: %s", strings.TrimSpace(string(reason)))
			}
			// 다른 창이 동시에 띄운 서버가 있어서 물러난 것이다. 그 서버를 계속 기다린다.
		default:
		}
	}
	return nil, fmt.Errorf("서버가 응답하지 않아요 (자세한 내용: %s)", message.LogPath(dir))
}

// startServer는 이 프로그램을 서버로 한 번 더 실행한다. 서버가 끝나면 exited로 알려 준다.
func startServer(dir string, cols, rows int) (exited <-chan error, err error) {
	program, err := os.Executable()
	if err != nil {
		return nil, err
	}
	log, err := os.OpenFile(message.LogPath(dir), os.O_CREATE|os.O_WRONLY|os.O_APPEND|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, err
	}
	defer log.Close()

	// 뒤에 붙인 세 낱말은 main.go가 보고 서버로 돌게 한다.
	server := exec.Command(program, "server", strconv.Itoa(cols), strconv.Itoa(rows))
	server.Stdout, server.Stderr = log, log
	// 이 터미널 창과의 연결을 끊는다. 그래야 창을 닫아도 서버가 같이 꺼지지 않는다.
	server.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := server.Start(); err != nil {
		return nil, err
	}
	done := make(chan error, 1)
	go func() { done <- server.Wait() }()
	return done, nil
}

// show는 진짜 터미널을 빌려서, 서버가 작별 인사를 할 때까지 그림을 보여 준다.
func show(server *message.Link, stdin int) (goodbye string, err error) {
	resized := make(chan os.Signal, 1)
	signal.Notify(resized, syscall.SIGWINCH)
	stopped := make(chan os.Signal, 1)
	signal.Notify(stopped, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)

	// 진짜 터미널이 키를 가공하지 않게 한다. 그래야 Ctrl+C나 방향키도 셸까지 간다.
	original, err := term.MakeRaw(stdin)
	if err != nil {
		return "", err
	}
	defer term.Restore(stdin, original)

	// 별도의 화면으로 바꿔서 그리고, 끝나면 원래 보던 화면으로 돌아간다.
	os.Stdout.WriteString(ansi.SetModeAltScreenSaveCursor)
	defer os.Stdout.WriteString(ansi.ResetMode(message.SharedModes...) + ansi.ResetMode(message.MouseModes...) + ansi.ShowCursor + ansi.ResetModeAltScreenSaveCursor)

	// 창 크기를 먼저 알려야 서버가 그림을 보내기 시작한다.
	resized <- syscall.SIGWINCH
	go func() {
		for range resized {
			if cols, rows, err := term.GetSize(stdin); err == nil {
				server.Send(message.Request{Cols: cols, Rows: rows}, 0)
			}
		}
	}()
	go func() {
		buf := make([]byte, 32*1024)
		for {
			n, err := os.Stdin.Read(buf)
			if err != nil || server.Send(message.Request{Keys: buf[:n]}, 0) != nil {
				return
			}
		}
	}()

	replies := make(chan message.Reply)
	go func() {
		defer close(replies)
		for {
			var r message.Reply
			if server.Receive(&r) != nil {
				return
			}
			replies <- r
		}
	}()
	for {
		select {
		case r, ok := <-replies:
			if !ok {
				return "", errors.New("서버와 연결이 끊겼어요")
			}
			if r.Goodbye != "" {
				return r.Goodbye, nil
			}
			os.Stdout.Write(r.Draw)
		case <-stopped: // 창이 닫혔다. 서버와 셸은 계속 돈다.
			return "", nil
		}
	}
}
