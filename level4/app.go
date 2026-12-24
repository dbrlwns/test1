package main

import (
	"bytes"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

const (
	paneCount  = 2
	commandKey = "\x02" // Ctrl+B. 이 키 다음에 누른 키는 셸이 아니라 이 프로그램이 받는다.
)

// 선택된 칸의 프로그램이 이 설정을 켜면 진짜 터미널에도 켠다.
// 그래야 방향키와 붙여넣기가 그 프로그램이 기대하는 모양으로 들어온다.
var sharedModes = []ansi.Mode{ansi.ModeCursorKeys, ansi.ModeBracketedPaste}

// app은 칸들을 갖고 있으면서 키 입력을 나눠 주고 화면을 합쳐 그린다.
type app struct {
	mu         sync.Mutex // 여러 고루틴이 아래 값들을 함께 쓰므로, 한 번에 하나만 만지게 한다.
	panes      []*pane
	focus      int // 키 입력을 받는 칸
	cols, rows int
	drawn      []string // 지난번에 그린 줄들. 달라진 줄만 다시 그리려고 기억한다.
	search     *search  // 검색 화면. 닫혀 있으면 nil
	problem    string   // 기록을 저장하지 못한 이유

	history *history
	changed chan struct{} // 다시 그릴 것이 생겼다
	leave   chan struct{} // 사용자가 화면만 닫으려고 한다
	done    chan struct{} // 모든 셸이 끝났다
}

func newApp(cols, rows int) (*app, error) {
	dir, err := dataDir()
	if err != nil {
		return nil, err
	}
	hookDir, err := installHooks(dir)
	if err != nil {
		return nil, err
	}
	history, err := openHistory(dir)
	if err != nil {
		return nil, fmt.Errorf("기록 파일을 열지 못했어요: %w", err)
	}

	a := &app{history: history, changed: make(chan struct{}, 1), leave: make(chan struct{}, 1), done: make(chan struct{})}
	a.setSize(cols, rows)
	for _, width := range split(a.cols, paneCount) {
		p, err := newPane(width, a.rows-1, hookDir)
		if err != nil {
			return nil, err
		}
		a.panes = append(a.panes, p)
	}
	a.layout()
	for _, p := range a.panes {
		go a.watch(p)
	}
	return a, nil
}

// watch는 셸이 끝날 때까지 출력을 읽어 화면 표에 적고, 끝난 명령을 저장한다.
func (a *app) watch(p *pane) {
	buf := make([]byte, 32*1024)
	for {
		n, err := p.terminal.Read(buf)
		a.mu.Lock()
		p.screen.Write(buf[:n])
		var finished []command
		if p.recorder != nil {
			finished, p.recorder.finished = p.recorder.finished, nil
		}
		a.mu.Unlock()
		a.save(finished) // 저장하는 동안 화면이 멈추지 않도록 잠금을 푼 뒤에 한다.
		a.requestDraw()
		if err != nil {
			break // 셸이 끝났다
		}
	}
	p.close()
	a.remove(p)
}

func (a *app) save(commands []command) {
	for _, c := range commands {
		problem := ""
		if err := a.history.save(c); err != nil {
			problem = err.Error()
		}
		a.mu.Lock()
		a.problem = problem
		a.mu.Unlock()
	}
}

// remove는 셸이 끝난 칸을 없애고 남은 칸을 넓힌다.
func (a *app) remove(p *pane) {
	a.mu.Lock()
	defer a.mu.Unlock()
	i := slices.Index(a.panes, p)
	a.panes = slices.Delete(a.panes, i, i+1)
	if len(a.panes) == 0 {
		close(a.done)
		return
	}
	if a.focus > i || a.focus == len(a.panes) {
		a.focus--
	}
	a.layout()
	a.requestDraw()
}

// ---- 자리 배치 ----

func (a *app) resize(cols, rows int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.setSize(cols, rows)
	a.layout()
	a.requestDraw()
}

// setSize는 창이 아무리 작아도 칸마다 최소 한 글자는 들어가게 한다.
func (a *app) setSize(cols, rows int) {
	a.cols, a.rows = max(cols, 2*paneCount-1), max(rows, 2)
}

// layout은 칸들을 왼쪽부터 나란히 놓는다. 맨 아래 한 줄은 안내 줄로 남긴다.
func (a *app) layout() {
	x := 0
	for i, width := range split(a.cols, len(a.panes)) {
		a.panes[i].place(x, width, a.rows-1)
		x += width + 1
	}
	a.drawn = nil // 자리가 바뀌었으니 전부 다시 그린다.
}

// split은 창 너비를 n칸으로 나눈다. 칸과 칸 사이에는 구분선이 한 열씩 들어간다.
func split(cols, n int) []int {
	widths := make([]int, n)
	usable := cols - (n - 1)
	for i := range widths {
		widths[i] = usable / n
		if i < usable%n {
			widths[i]++
		}
	}
	return widths
}

// ---- 합쳐 그리기 ----

func (a *app) requestDraw() {
	select {
	case a.changed <- struct{}{}:
	default: // 이미 신호가 가 있으면, 곧 한 번에 그려진다.
	}
}

// redraw는 새로 접속한 창을 위해 처음부터 전부 다시 그리게 한다.
func (a *app) redraw() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.drawn = nil
	a.requestDraw()
}

// frame은 칸들의 화면 표를 한 화면으로 합쳐서, 지난번과 달라진 줄만 그리는 신호를 만든다.
func (a *app) frame() []byte {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.panes) == 0 {
		return nil
	}

	if a.search != nil {
		return a.searchFrame()
	}

	rows := make([]string, a.rows)
	for i, p := range a.panes {
		for y, line := range strings.Split(p.screen.Render(), "\n") {
			if i > 0 {
				rows[y] += moveTo(p.x-1, y) + "│"
			}
			rows[y] += moveTo(p.x, y) + line
		}
		rows[a.rows-1] += moveTo(p.x, a.rows-1) + a.label(i)
	}

	p := a.panes[a.focus]
	cursor := p.screen.CursorPosition()
	return a.paint(rows, p.x+cursor.X, cursor.Y, !p.screen.CursorHidden(), p.modes)
}

func (a *app) searchFrame() []byte {
	rows, cursor := a.search.draw(a.cols, a.rows)
	for y := range rows {
		rows[y] = moveTo(0, y) + rows[y]
	}
	return a.paint(rows, cursor, 0, true, nil)
}

// paint는 지난번과 달라진 줄만 그리고, 커서와 터미널 설정을 맞추는 신호를 만든다.
func (a *app) paint(rows []string, x, y int, showCursor bool, modes map[ansi.Mode]bool) []byte {
	var out bytes.Buffer
	out.WriteString(ansi.SetModeSynchronizedOutput + ansi.HideCursor)
	if a.drawn == nil {
		out.WriteString(ansi.EraseEntireScreen)
	}
	for i, row := range rows {
		if a.drawn == nil || row != a.drawn[i] {
			out.WriteString(row)
		}
	}
	a.drawn = rows

	// 진짜 터미널의 커서와 설정은 하나뿐이므로 선택된 칸을 따라간다.
	for _, mode := range sharedModes {
		if modes[mode] {
			out.WriteString(ansi.SetMode(mode))
		} else {
			out.WriteString(ansi.ResetMode(mode))
		}
	}
	out.WriteString(moveTo(x, y))
	if showCursor {
		out.WriteString(ansi.ShowCursor)
	}
	out.WriteString(ansi.ResetModeSynchronizedOutput)
	return out.Bytes()
}

// label은 i번째 칸 아래에 붙는 안내다. 선택된 칸만 색을 뒤집어 눈에 띄게 한다.
func (a *app) label(i int) string {
	style, text := "\x1b[2m", " Ctrl+B → 누르면 이 칸으로"
	switch {
	case i == a.focus:
		style, text = "\x1b[7m", " Ctrl+B / 검색 · Ctrl+B D 화면만 닫기"
		if a.problem != "" {
			text = " 기록 저장 실패: " + a.problem
		} else if a.panes[i].recorder == nil {
			text = " 지금 이 칸 · zsh가 아니라 기록 안 함"
		}
	case i < a.focus:
		text = " Ctrl+B ← 누르면 이 칸으로"
	}
	return style + fit(text, a.panes[i].screen.Width()) + ansi.ResetStyle
}

// fit은 글자를 너비에 딱 맞게 자르거나 빈칸으로 채운다. 한글은 두 칸으로 센다.
func fit(text string, width int) string {
	text = ansi.Truncate(text, width, "…")
	return text + strings.Repeat(" ", width-ansi.StringWidth(text))
}

func moveTo(x, y int) string {
	return ansi.CursorPosition(x+1, y+1) // 터미널은 1부터 센다
}

// ---- 키 입력 나눠 주기 ----

// keyboard는 접속한 창 하나의 키보드다.
type keyboard struct {
	app         *app
	commandNext bool // 방금 Ctrl+B를 눌렀다
}

// press는 키 입력을 선택된 칸의 셸에 보낸다. Ctrl+B 다음에 온 키 하나만 이 프로그램이 쓴다.
func (k *keyboard) press(data []byte) {
	a := k.app
	for len(data) > 0 {
		if k.commandNext || a.searching() {
			var key string
			key, data = firstKey(data)
			if k.commandNext {
				k.commandNext = false
				a.command(key)
			} else {
				a.searchKey(key)
			}
			continue
		}
		var text []byte
		text, data, k.commandNext = bytes.Cut(data, []byte(commandKey))
		a.send(text)
	}
}

func (a *app) command(key string) {
	switch key {
	case "\x1b[D", "\x1bOD": // ←
		a.moveFocus(-1)
	case "\x1b[C", "\x1bOC": // →
		a.moveFocus(+1)
	case "/":
		a.mu.Lock()
		a.search, a.drawn = newSearch(a.history), nil
		a.mu.Unlock()
		a.requestDraw()
	case "d", "D", "ㅇ": // 한글 입력 상태에서 누른 D도 받는다.
		select {
		case a.leave <- struct{}{}:
		default:
		}
	case commandKey: // Ctrl+B를 두 번 누르면 셸에 Ctrl+B를 보낸다.
		a.send([]byte(commandKey))
	}
}

func (a *app) searching() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.search != nil
}

func (a *app) searchKey(key string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.search.key(key) {
		a.search, a.drawn = nil, nil
	}
	a.requestDraw()
}

func (a *app) moveFocus(step int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.focus = min(max(a.focus+step, 0), len(a.panes)-1)
	a.requestDraw()
}

func (a *app) send(data []byte) {
	a.mu.Lock()
	var terminal io.Writer
	if len(a.panes) > 0 {
		terminal = a.panes[a.focus].terminal
	}
	a.mu.Unlock()
	// 셸이 입력을 받지 않으면 여기서 멈춘다. 그동안에도 화면은 그려야 하므로 잠금을 푼 뒤에 쓴다.
	if terminal != nil && len(data) > 0 {
		terminal.Write(data)
	}
}

// firstKey는 맨 앞의 키 하나를 떼어 낸다. 방향키는 "\x1b[C"처럼, 한글은 세 바이트로 들어온다.
func firstKey(data []byte) (key string, rest []byte) {
	_, n := utf8.DecodeRune(data)
	if len(data) > 2 && data[0] == '\x1b' && (data[1] == '[' || data[1] == 'O') {
		n = 3
		for n < len(data) && (data[n-1] < '@' || data[n-1] > '~') {
			n++
		}
	}
	return string(data[:n]), data[n:]
}
