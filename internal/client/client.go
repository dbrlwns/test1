//go:build !windows

package client

// 이 파일은 터미널 판의 화면이다. 윈도우에는 앱만 만들어서 넣지 않는다.

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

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
	conn, err := Connect(dir, cols, rows)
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
