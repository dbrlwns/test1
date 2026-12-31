// Package pane은 화면의 한 칸을 맡는다. 셸을 가짜 터미널에서 돌리고, 셸의 출력을 화면 표에 적고,
// 어떤 명령이 끝났는지 알아낸다.
package pane

import (
	"crypto/rand"
	_ "embed"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"

	"charm.land/cvt"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"exgo/internal/history"
	"exgo/internal/message"
)

// Pane은 화면의 한 칸이다. 셸이 연결된 가짜 터미널과, 셸의 출력을 해석해 둔 화면 표를 갖는다.
//
// Pane은 스스로 잠그지 않는다. 여러 고루틴이 함께 쓸 때는 쓰는 쪽이 잠가서 한 번에 하나만 만지게 한다.
// Read, Write, Close는 셸을 기다리느라 멈출 수 있으니, 이 셋만 잠금을 푼 채로 부른다.
type Pane struct {
	Screen *cvt.Emulator      // 화면 표
	Modes  map[ansi.Mode]bool // 칸 안의 프로그램이 켜 둔 터미널 설정
	Key    string             // 칸마다 다른 값. 칸 안의 Claude가 어느 칸에 있는지 알려 줄 때 쓴다.
	X, Y   int                // 창에서 이 칸이 시작되는 열과 줄
	Alert  string             // 이 칸의 Claude에게 생긴 일. 탭 줄에 붙일 표시고, 없으면 비어 있다.
	// Status는 Alert를 짧게 쓴 말이다. 무엇을 기다리는지도 알려 준다.
	Status string
	// Session은 이 칸의 기록에 적는 세션 번호다. 저장한 쪽이 채우고, 아직 저장하지 못했으면 0이다.
	Session int64
	// Offered는 되살린 칸의 프롬프트에 적어 뒀지만 아직 이어 가지 않은 대화의 번호다. 다른 명령을 실행하면 비운다.
	Offered string
	Scroll  *Scroll // 위로 올려 보는 화면. 올려 보지 않으면 nil

	terminal *terminal // 셸과 가짜 터미널. 운영체제마다 다르다(terminal_darwin.go, terminal_windows.go)
	recorder *recorder // 명령을 지켜보는 담당. zsh와 PowerShell이 아니면 nil
	pen      uv.Style  // 다음에 출력할 글자의 색과 모양
	held     []byte    // 도중에 끊긴 신호. 나머지가 오면 이어서 적는다
	last     []byte    // 지난 출력의 마지막 글자. 영어면 nil이다
	prepared string    // 셸이 입력을 받을 수 있게 되면 프롬프트에 적어 둘 명령

	conversation string           // 이 칸의 Claude와 나누는 대화의 번호
	talking      *history.Command // 그 Claude를 켠 명령. 이 명령이 끝나면 대화도 끝난 것이다
}

//go:embed hooks.ps1
var powershellHooks string

// Hooks는 셸이 하는 일을 이 프로그램에 알리게 하는 파일들이다.
type Hooks struct {
	Zsh    string // InstallHooks가 알려 준 폴더. 비어 있으면 명령을 기록하지 않는다.
	Claude string // claude.Install이 알려 준 설정 파일. 비어 있으면 Claude에게 생긴 일을 알 수 없다.
	Hook   string // Claude에게 생긴 일을 알리는 프로그램. PowerShell만 쓴다.
}

// New는 directory에서 셸을 하나 띄워 칸을 만든다. 그사이 지워진 폴더면 서버가 켜진 폴더에서 띄운다.
func New(width, height int, directory string, hooks Hooks) (*Pane, error) {
	shell := shellCommand()
	if info, err := os.Stat(directory); err == nil && info.IsDir() {
		shell.Dir = directory
	}
	screen := cvt.NewEmulator(width, height)
	// 셸의 대화 상대는 진짜 터미널이 아니라 화면 표다. 그래서 화면 표가 이해하는 종류를 알려 준다.
	shell.Env = append(os.Environ(), "TERM=xterm-256color", "TERM_PROGRAM=exgo", message.InsideKey+"=1")
	key := rand.Text()
	var record *recorder
	if filepath.Base(shell.Path) == "zsh" && hooks.Zsh != "" {
		record = newRecorder(screen, false)
		shell.Env = append(shell.Env, record.env(hooks)...)
		shell.Env = append(shell.Env, message.PaneKey+"="+key)
	}
	if name := strings.ToLower(filepath.Base(shell.Path)); name == "pwsh.exe" || name == "powershell.exe" {
		record = newRecorder(screen, true)
		shell.Args = append(shell.Args, "-NoExit", "-Command", powershellHooks)
		shell.Env = append(shell.Env, "EXGO_SECRET="+record.secret, "EXGO_CLAUDE="+hooks.Claude, "EXGO_HOOK="+hooks.Hook, message.PaneKey+"="+key)
	}
	terminal, err := startTerminal(shell, width, height)
	if err != nil {
		return nil, err
	}

	p := &Pane{
		Screen:   screen,
		Key:      key,
		Modes:    map[ansi.Mode]bool{},
		terminal: terminal,
		recorder: record,
	}
	p.follow()
	// 프로그램이 "커서가 어디 있어?"처럼 물으면 화면 표가 답을 내놓는다. 그 답을 셸 쪽에 전한다.
	go io.Copy(terminal, p.Screen)
	return p, nil
}

// follow는 화면 표가 알려 주지 않는 것, 곧 칸 안의 프로그램이 켠 설정과 지금 글자 색을 따로 적어 두게 한다.
func (p *Pane) follow() {
	p.Screen.SetCallbacks(cvt.Callbacks{
		EnableMode:  func(mode ansi.Mode) { p.Modes[mode] = true },
		DisableMode: func(mode ansi.Mode) { delete(p.Modes, mode) },
	})
	p.Screen.RegisterCsiHandler('m', func(params ansi.Params) bool {
		uv.ReadStyle(params, &p.pen)
		return false // 화면 표도 처리해야 한다
	})
}

// Read는 셸의 출력이 나올 때까지 기다렸다가 buf에 담는다. 셸이 끝났으면 오류를 돌려준다.
func (p *Pane) Read(buf []byte) (int, error) { return p.terminal.Read(buf) }

// Write는 키 입력을 셸에 보낸다. 셸이 입력을 받지 않으면 받을 때까지 기다린다.
func (p *Pane) Write(keys []byte) (int, error) { return p.terminal.Write(keys) }

// Update는 셸의 출력을 화면 표에 적고, 그 사이에 시작했거나 끝나서 저장해야 하는 명령들을 돌려준다.
// 시작할 때 돌려준 명령은 끝날 때 내용을 채워 다시 돌려준다. 그래서 Update와 Stop을 부르는 고루틴만 그 내용을 만질 수 있다.
func (p *Pane) Update(output []byte) (unsaved []*history.Command) {
	p.Screen.Write(p.spellOut(output))
	if p.recorder != nil {
		unsaved, p.recorder.unsaved = p.recorder.unsaved, nil
	}
	if p.Running() || len(unsaved) > 0 {
		p.Offered = ""
	}
	return unsaved
}

// Stop은 셸이 끝난 뒤에 부른다. 그때까지 끝나지 않은 명령이 있으면, 화면에 나온 데까지 적어서 돌려준다.
func (p *Pane) Stop() (unsaved []*history.Command) {
	if p.Running() {
		p.recorder.end()
	}
	return p.Update(nil)
}

// Records는 이 칸에서 한 일이 기록되는지 알려 준다. zsh는 명령과 Claude 대화를, PowerShell은 명령의 출력을 뺀 나머지를 기록한다.
func (p *Pane) Records() bool { return p.recorder != nil }

// RecordsOutput은 명령의 출력과 종료 코드도 기록되는지 알려 준다. zsh만 기록한다.
func (p *Pane) RecordsOutput() bool { return p.recorder != nil && !p.recorder.watching }

// Running은 이 칸에서 명령이 실행 중인지 알려 준다. zsh와 PowerShell에서 실행한 명령만 알 수 있고, zsh에서 빈칸으로 시작한 명령은 알 수 없다.
func (p *Pane) Running() bool { return p.recorder != nil && p.recorder.running != nil }

// Command는 실행 중인 명령이다. 없거나 알 수 없으면 비어 있다.
func (p *Pane) Command() string {
	if !p.Running() {
		return ""
	}
	return p.recorder.running.Text
}

// AtPrompt는 셸이 명령을 입력받으려고 기다리는지 알려 준다. zsh와 PowerShell이 아니면 알 수 없어서 늘 false다.
func (p *Pane) AtPrompt() bool {
	if p.recorder != nil && p.recorder.watching {
		return p.recorder.waiting && !p.Screen.IsAltScreen()
	}
	// zsh는 입력을 기다리는 동안에만 bracketed paste를 켠다. 빈칸으로 시작해 기록하지 않는 vim도 켤 수 있어서 화면도 본다.
	return p.Records() && !p.Running() && p.Modes[ansi.ModeBracketedPaste] && !p.Screen.IsAltScreen()
}

// Prepare는 프롬프트에 적어 둘 명령을 정한다. 실행은 사용자가 Enter를 눌러서 한다.
func (p *Pane) Prepare(command string) { p.prepared = command }

// Prepared는 적어 둘 명령이 있고 셸이 받을 준비가 됐으면, 셸에 보낼 글자를 한 번만 돌려준다.
// 붙여넣기로 보내므로, 여러 줄이어도 줄마다 실행되지 않는다.
func (p *Pane) Prepared() (keys []byte) {
	if p.prepared == "" || !p.AtPrompt() {
		return nil
	}
	command := p.prepared
	p.prepared = ""
	if !p.recorder.watching {
		return []byte(ansi.BracketedPasteStart + command + ansi.BracketedPasteEnd)
	}
	// PowerShell은 붙여넣기 신호를 모른다. 줄바꿈이 있으면 그 줄이 바로 실행되므로 적지 않는다.
	if strings.ContainsAny(command, "\r\n") {
		return nil
	}
	return []byte(command)
}

// Talk는 이 칸의 Claude가 어떤 대화를 나누는지 적어 둔다. 시크릿 모드에서는 적지 않는다.
func (p *Pane) Talk(conversation string) {
	if p.Records() && p.Running() && !p.Private() {
		p.conversation, p.talking = conversation, p.recorder.running
	}
}

// Conversation은 이 칸에 켜져 있는 Claude의 대화 번호다. Claude가 꺼졌거나 알 수 없으면 비어 있다.
func (p *Pane) Conversation() string {
	if !p.Running() || p.talking != p.recorder.running {
		return ""
	}
	return p.conversation
}

// Private은 이 칸이 시크릿 모드인지 알려 준다.
func (p *Pane) Private() bool { return p.recorder != nil && p.recorder.private }

// SetPrivate은 시크릿 모드를 켜고 끈다. 켜면 그 순간부터 하는 일을 저장하지 않는다.
// 이미 실행 중이던 명령은 켜기 전까지의 출력만 저장한다. 기록하지 않는 칸에서는 아무 일도 하지 않는다.
func (p *Pane) SetPrivate(on bool) {
	if !p.Records() {
		return
	}
	if on {
		p.recorder.keep()
	}
	p.recorder.private = on
}

// WantsMouse는 칸 안의 프로그램이 마우스를 직접 쓰는지 알려 준다. Claude와 vim이 그렇다.
func (p *Pane) WantsMouse() bool {
	return p.Modes[ansi.ModeMouseNormal] || p.Modes[ansi.ModeMouseButtonEvent] || p.Modes[ansi.ModeMouseAnyEvent]
}

// MouseKeys는 칸의 (x, y)에서 생긴 마우스 신호를, 칸 안의 프로그램이 알아듣는 모양으로 만든다.
// 받지 않겠다고 한 신호면 비어 있다. cvt의 SendMouse는 프로그램이 입력을 받을 때까지 멈춰서 쓰지 않는다.
func (p *Pane) MouseKeys(button, x, y int, release bool) []byte {
	const motion = 32
	if !p.WantsMouse() || button&motion != 0 && !p.Modes[ansi.ModeMouseButtonEvent] && !p.Modes[ansi.ModeMouseAnyEvent] {
		return nil
	}
	x, y = min(max(x, 0), p.Screen.Width()-1), min(max(y, 0), p.Screen.Height()-1)
	if p.Modes[ansi.ModeMouseExtSgr] {
		return []byte(ansi.MouseSgr(byte(button), x, y, release))
	}
	if release {
		button |= 3 // 옛 방식은 어느 단추를 뗐는지 알려 주지 못한다
	}
	const last = 222 // 옛 방식이 나타낼 수 있는 마지막 자리
	return []byte{'\x1b', '[', 'M', byte(button + 32), byte(min(x, last) + 33), byte(min(y, last) + 33)}
}

// WheelKeys는 화면 전체를 쓰지만 마우스는 모르는 프로그램(less, man)에서 휠 대신 보낼 방향키다. 그런 프로그램이 아니면 비어 있다.
func (p *Pane) WheelKeys(lines int) []byte {
	if !p.Screen.IsAltScreen() {
		return nil
	}
	key := "\x1b["
	if p.Modes[ansi.ModeCursorKeys] {
		key = "\x1bO"
	}
	if lines < 0 {
		return []byte(strings.Repeat(key+"A", -lines))
	}
	return []byte(strings.Repeat(key+"B", lines))
}

// Folder는 셸이 지금 있는 폴더다. 셸이 끝났으면 빈 글자를 돌려준다.
func (p *Pane) Folder() string {
	if p.recorder != nil && p.recorder.folder != "" {
		return p.recorder.folder
	}
	return p.terminal.folder()
}

// Place는 칸을 창의 x열 y줄에 놓고 크기를 맞춘다.
func (p *Pane) Place(x, y, width, height int) {
	p.X, p.Y = x, y
	if width == p.Screen.Width() && height == p.Screen.Height() {
		return
	}
	p.Scroll = nil // 너비가 바뀌면 줄이 다시 나뉘어서, 보던 자리를 찾을 수 없다
	if width != p.Screen.Width() {
		p.erasePrompt()
	}
	p.Screen.Resize(width, height)
	p.terminal.resize(width, height)
}

// erasePrompt는 zsh가 입력을 기다리고 있으면 프롬프트 줄을 지운다. 너비가 바뀌면 zsh가 옛 프롬프트의
// 줄 수만큼 올라가서 다시 그리는데, 그 전에 화면 표가 긴 프롬프트를 여러 줄로 나누면 조각이 남는다.
func (p *Pane) erasePrompt() {
	screen := p.Screen
	if !p.RecordsOutput() || !p.AtPrompt() { // PowerShell의 화면은 윈도우의 가짜 터미널이 다시 그린다
		return
	}
	cursor := screen.CursorPosition().Y
	top := cursor
	for top > 0 && !strings.Contains(screen.Text(image.Pt(screen.Width()-1, top-1), image.Pt(0, top)), "\n") {
		top--
	}
	fmt.Fprintf(screen, "\x1b[%d;1H\x1b[J\x1b[%d;1H", top+1, cursor+1)
}

// Hangup은 셸에 터미널이 닫혔다고 알린다. 셸은 실행 중인 명령과 함께 끝나고, 그러면 Read가 오류를 돌려준다.
func (p *Pane) Hangup() {
	if p.Running() {
		// 신호를 받은 셸은 "zsh: hangup"처럼 출력이 아닌 말을 남기므로, 지금까지의 출력만 저장한다.
		p.recorder.keep()
		p.recorder.closing = true
	}
	p.terminal.hangup()
}

// Close는 셸이 끝난 뒤에 남은 것들을 정리한다. 다른 고루틴이 이 칸을 더는 만지지 않을 때 부른다.
func (p *Pane) Close() {
	p.terminal.wait()
	p.Screen.Close()
	p.terminal.Close()
}
