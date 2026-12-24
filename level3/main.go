// 화면을 둘로 나누고, 실행한 명령과 출력을 SQLite에 기록해 검색하는 작은 다중 터미널.
//
//	main.go     진짜 터미널을 빌리고, 끝나면 원래대로 돌려준다
//	app.go      키 입력을 칸에 나눠 주고, 칸들을 한 화면으로 합쳐 그린다
//	pane.go     칸 하나: 셸 + 가짜 터미널 + 화면 표
//	record.go   명령의 시작과 끝을 알아내고 출력을 잘라 낸다 (hooks.zsh와 짝)
//	history.go  SQLite에 저장하고 찾는다
//	search.go   검색 화면
package main

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"charm.land/cvt"
	"github.com/charmbracelet/x/ansi"
	"golang.org/x/term"
)

// 출력이 아무리 쏟아져도 1초에 60번까지만 그린다.
const drawInterval = time.Second / 60

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "오류:", err)
		os.Exit(1)
	}
}

func run() error {
	stdin := int(os.Stdin.Fd())
	if !term.IsTerminal(stdin) {
		return errors.New("터미널 안에서 실행해 주세요")
	}

	// 크기를 재기 전에 등록해야 그 사이에 바뀐 창 크기를 놓치지 않는다.
	resized := make(chan os.Signal, 1)
	signal.Notify(resized, syscall.SIGWINCH)
	stopped := make(chan os.Signal, 1)
	signal.Notify(stopped, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)

	cols, rows, err := term.GetSize(stdin)
	if err != nil {
		return err
	}
	a, err := newApp(cols, rows)
	if err != nil {
		return err
	}

	// 진짜 터미널이 키를 가공하지 않게 한다. 그래야 Ctrl+C나 방향키도 셸까지 간다.
	original, err := term.MakeRaw(stdin)
	if err != nil {
		return err
	}
	defer term.Restore(stdin, original)

	// 별도의 화면으로 바꿔서 그리고, 끝나면 원래 보던 화면으로 돌아간다.
	os.Stdout.WriteString(ansi.SetModeAltScreenSaveCursor)
	defer os.Stdout.WriteString(ansi.ResetMode(sharedModes...) + ansi.ShowCursor + ansi.ResetModeAltScreenSaveCursor)

	go a.readKeys(os.Stdin)

	quiet := time.NewTimer(cvt.SyncTimeout)
	for {
		select {
		case <-a.changed:
			os.Stdout.Write(a.frame())
			quiet.Reset(cvt.SyncTimeout)
			time.Sleep(drawInterval)
		case <-quiet.C:
			// 프로그램이 화면을 그리다 말고 죽으면 화면 표가 잠시 옛 모습을 보여 준다.
			// 조용해진 뒤에 한 번 더 그려서 마지막 모습을 맞춘다.
			os.Stdout.Write(a.frame())
		case <-resized:
			if cols, rows, err := term.GetSize(stdin); err == nil {
				a.resize(cols, rows)
			}
		case <-a.done:
			return nil
		case <-stopped:
			return nil
		}
	}
}
