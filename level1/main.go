// 셸 하나를 가짜 터미널(PTY)에 띄우고 진짜 터미널과 이어 준다.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"syscall"

	"github.com/creack/pty"
	"golang.org/x/term"
)

func main() {
	err := run()

	// 셸이 실패 코드로 끝난 것은 이 프로그램의 오류가 아니므로 코드만 그대로 넘긴다.
	var shellExit *exec.ExitError
	if errors.As(err, &shellExit) {
		os.Exit(shellExit.ExitCode())
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "오류:", err)
		os.Exit(1)
	}
}

func run() error {
	stdin := int(os.Stdin.Fd())
	if !term.IsTerminal(stdin) {
		return errors.New("터미널 안에서 실행해 주세요")
	}
	fmt.Println("새 셸을 띄웠어요. 끝내려면 exit를 입력하세요.")

	// 진짜 터미널이 키를 가공하지 않게 한다. 그래야 Ctrl+C나 방향키도 셸까지 간다.
	original, err := term.MakeRaw(stdin)
	if err != nil {
		return err
	}
	defer term.Restore(stdin, original)

	// 크기를 재기 전에 등록해야 그 사이에 바뀐 창 크기를 놓치지 않는다.
	resized := make(chan os.Signal, 1)
	signal.Notify(resized, syscall.SIGWINCH)

	size, err := pty.GetsizeFull(os.Stdin)
	if err != nil {
		return err
	}
	shell := exec.Command(shellPath())
	terminal, err := pty.StartWithSize(shell, size)
	if err != nil {
		return err
	}
	defer terminal.Close()

	go func() {
		for range resized {
			pty.InheritSize(os.Stdin, terminal)
		}
	}()

	go io.Copy(terminal, os.Stdin) // 키 입력 → 셸

	_, err = io.Copy(os.Stdout, terminal) // 셸 출력 → 내 화면
	// 셸이 끝나면 macOS는 EOF를, 리눅스는 EIO를 준다. 둘 다 정상 종료다.
	if err != nil && !errors.Is(err, syscall.EIO) {
		return err
	}
	return shell.Wait()
}

func shellPath() string {
	if path := os.Getenv("SHELL"); path != "" {
		return path
	}
	return "/bin/sh"
}
