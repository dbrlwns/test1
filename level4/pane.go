package main

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"charm.land/cvt"
	"github.com/charmbracelet/x/ansi"
	"github.com/creack/pty"
)

// 칸 안의 프로그램이 이 환경 변수를 보고, 자기가 이 프로그램 안에 있다는 걸 안다.
const insideKey = "MULTITERM"

// pane은 화면의 한 칸이다. 셸이 연결된 가짜 터미널과, 셸의 출력을 해석해 둔 화면 표를 갖는다.
type pane struct {
	shell    *exec.Cmd
	terminal *os.File           // 가짜 터미널(PTY)
	screen   *cvt.Emulator      // 화면 표
	modes    map[ansi.Mode]bool // 칸 안의 프로그램이 켜 둔 터미널 설정
	x        int                // 창에서 이 칸이 시작되는 열
	recorder *recorder          // 명령 기록 담당. zsh가 아니면 nil
}

func newPane(width, height int, hookDir string) (*pane, error) {
	shell := exec.Command(shellPath())
	screen := cvt.NewEmulator(width, height)
	// 셸의 대화 상대는 진짜 터미널이 아니라 화면 표다. 그래서 화면 표가 이해하는 종류를 알려 준다.
	shell.Env = append(os.Environ(), "TERM=xterm-256color", "TERM_PROGRAM=multiterm", insideKey+"=1")
	var record *recorder
	if filepath.Base(shell.Path) == "zsh" {
		record = newRecorder(screen)
		shell.Env = append(shell.Env, record.env(hookDir)...)
	}
	terminal, err := pty.StartWithSize(shell, winsize(width, height))
	if err != nil {
		return nil, err
	}

	p := &pane{
		shell:    shell,
		terminal: terminal,
		screen:   screen,
		modes:    map[ansi.Mode]bool{},
		recorder: record,
	}
	p.screen.SetCallbacks(cvt.Callbacks{
		EnableMode:  func(mode ansi.Mode) { p.modes[mode] = true },
		DisableMode: func(mode ansi.Mode) { delete(p.modes, mode) },
	})
	// 프로그램이 "커서가 어디 있어?"처럼 물으면 화면 표가 답을 내놓는다. 그 답을 셸 쪽에 전한다.
	go io.Copy(terminal, p.screen)
	return p, nil
}

// place는 칸을 창의 x열에 놓고 크기를 맞춘다.
func (p *pane) place(x, width, height int) {
	p.x = x
	if width == p.screen.Width() && height == p.screen.Height() {
		return
	}
	p.screen.Resize(width, height)
	pty.Setsize(p.terminal, winsize(width, height))
}

// close는 셸이 끝난 뒤에 남은 것들을 정리한다.
func (p *pane) close() {
	p.shell.Wait()
	p.screen.Close()
	p.terminal.Close()
}

func winsize(width, height int) *pty.Winsize {
	return &pty.Winsize{Cols: uint16(width), Rows: uint16(height)}
}

func shellPath() string {
	if path := os.Getenv("SHELL"); path != "" {
		return path
	}
	return "/bin/sh"
}
