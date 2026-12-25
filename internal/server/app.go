package server

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"

	"exgo/internal/history"
	"exgo/internal/message"
	"exgo/internal/pane"
)

const (
	startPanes   = 2      // 처음에 만드는 칸의 수
	minPaneWidth = 10     // 새 칸을 만들 때 칸마다 남아야 하는 너비. 더 좁으면 안내 줄의 단축키도 보이지 않는다.
	commandKey   = "\x02" // Ctrl+B. 이 키 다음에 누른 키는 셸이 아니라 이 프로그램이 받는다.

	// commandGuide는 Ctrl+B를 누르면 맨 아랫줄에 나온다. macOS가 Ctrl+←와 Ctrl+→를 가로채서
	// 이 프로그램까지 오지 않으므로, 손을 떼라는 말을 맨 앞에 둔다.
	commandGuide = "Ctrl에서 손을 떼고 ← → 칸 이동, N 새 칸, W 칸 닫기, / 검색, D 화면만 닫기"
)

// app은 칸들을 갖고 있으면서 키 입력을 나눠 주고 화면을 합쳐 그린다.
type app struct {
	mu         sync.Mutex // 여러 고루틴이 아래 값들을 함께 쓰므로, 한 번에 하나만 만지게 한다.
	panes      []*pane.Pane
	focus      int // 키 입력을 받는 칸
	cols, rows int
	drawn      []string // 지난번에 그린 줄들. 달라진 줄만 다시 그리려고 기억한다.
	search     *search  // 검색 화면. 닫혀 있으면 nil
	problem    string   // 기록을 저장하지 못한 이유
	notice     string   // 다음 키를 누를 때까지 맨 아랫줄에 보여 줄 말

	hookDir string // 칸을 만들 때 넘겨줄, 표시 스크립트가 있는 폴더
	history *history.History
	changed chan struct{} // 다시 그릴 것이 생겼다
	leave   chan struct{} // 사용자가 화면만 닫으려고 한다
	done    chan struct{} // 모든 셸이 끝났다
}

func newApp(dir string, cols, rows int) (*app, error) {
	hookDir, err := pane.InstallHooks(dir)
	if err != nil {
		return nil, err
	}
	records, err := history.Open(dir)
	if err != nil {
		return nil, fmt.Errorf("기록 파일을 열지 못했어요: %w", err)
	}

	a := &app{hookDir: hookDir, history: records, changed: make(chan struct{}, 1), leave: make(chan struct{}, 1), done: make(chan struct{})}
	a.setSize(cols, rows)
	for _, width := range split(a.cols, startPanes) {
		p, err := pane.New(width, a.rows-1, hookDir)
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
func (a *app) watch(p *pane.Pane) {
	buf := make([]byte, 32*1024)
	for {
		n, err := p.Read(buf)
		a.mu.Lock()
		finished := p.Update(buf[:n])
		a.mu.Unlock()
		a.save(finished) // 저장하는 동안 화면이 멈추지 않도록 잠금을 푼 뒤에 한다.
		a.requestDraw()
		if err != nil {
			break // 셸이 끝났다
		}
	}
	a.remove(p) // 목록에서 먼저 뺀다. 그래야 닫힌 칸의 크기를 다른 고루틴이 바꾸려고 하지 않는다.
	p.Close()
}

func (a *app) save(commands []history.Command) {
	for _, c := range commands {
		problem := ""
		if err := a.history.Save(c); err != nil {
			problem = err.Error()
		}
		a.mu.Lock()
		a.problem = problem
		a.mu.Unlock()
	}
}

// addPane은 선택된 칸의 오른쪽에 새 칸을 만들고, 그 칸을 선택한다.
func (a *app) addPane() {
	a.mu.Lock()
	defer a.mu.Unlock()
	defer a.requestDraw()
	if len(a.panes) == 0 {
		return // 마지막 셸이 끝나서 서버도 끝나는 중이다
	}
	widths := split(a.cols, len(a.panes)+1)
	if slices.Min(widths) < minPaneWidth {
		a.notice = "창이 좁아서 칸을 더 만들 수 없어요. 창을 넓히거나 다른 칸을 닫아 주세요."
		return
	}
	i := a.focus + 1
	p, err := pane.New(widths[i], a.rows-1, a.hookDir)
	if err != nil {
		a.notice = "새 칸을 만들지 못했어요: " + err.Error()
		return
	}
	a.panes = slices.Insert(a.panes, i, p)
	a.focus = i
	a.layout()
	go a.watch(p)
}

// closePane은 선택된 칸의 셸을 끝낸다. 칸은 셸이 끝난 것을 본 watch가 없앤다.
// 명령이 실행 중이면 끝내지 않고 물어본 다음, 물어본 칸을 돌려준다. 이미 물어본 칸(asked)이면 바로 끝낸다.
func (a *app) closePane(asked *pane.Pane) *pane.Pane {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.panes) == 0 {
		return nil
	}
	p := a.panes[a.focus]
	if p.Running() && p != asked {
		a.notice = "실행 중인 명령이 있어요. 그래도 닫으려면 Ctrl+B W를 한 번 더 누르세요."
		a.requestDraw()
		return p
	}
	p.Hangup()
	return nil
}

// remove는 셸이 끝난 칸을 없애고 남은 칸을 넓힌다.
func (a *app) remove(p *pane.Pane) {
	a.mu.Lock()
	defer a.mu.Unlock()
	i := slices.Index(a.panes, p)
	a.panes = slices.Delete(a.panes, i, i+1)
	if len(a.panes) == 0 {
		close(a.done)
		return
	}
	// 선택된 칸이 닫히면 왼쪽 칸을 선택한다. 새 칸은 오른쪽에 생기므로, 닫으면 원래 있던 칸으로 돌아온다.
	if a.focus >= i {
		a.focus = max(a.focus-1, 0)
	}
	a.layout()
	a.requestDraw()
}

// ---- 자리 배치 ----

func (a *app) resize(cols, rows int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.setSize(cols, rows)
	a.notice = "" // 창을 넓혔거나 새 창이 접속했으니 지난 말은 지운다.
	a.layout()
	a.requestDraw()
}

// setSize는 창이 아무리 낮아도 칸 한 줄과 안내 줄은 들어가게 한다.
func (a *app) setSize(cols, rows int) {
	a.cols, a.rows = cols, max(rows, 2)
}

// layout은 칸들을 왼쪽부터 나란히 놓는다. 맨 아래 한 줄은 안내 줄로 남긴다.
func (a *app) layout() {
	x := 0
	for i, width := range split(a.cols, len(a.panes)) {
		a.panes[i].Place(x, width, a.rows-1)
		x += width + 1
	}
	a.drawn = nil // 자리가 바뀌었으니 전부 다시 그린다.
}

// split은 창 너비를 n칸으로 나눈다. 칸과 칸 사이에는 구분선이 한 열씩 들어간다.
// 창이 아무리 좁아도 칸마다 최소 한 글자는 들어가게 한다.
func split(cols, n int) []int {
	widths := make([]int, n)
	usable := max(cols-(n-1), n)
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
	rows[a.rows-1] = moveTo(0, a.rows-1) + ansi.EraseEntireLine // 구분선 자리까지 쓰는 notice가 남지 않게 한다.
	for i, p := range a.panes {
		for y, line := range strings.Split(p.Screen.Render(), "\n") {
			if i > 0 {
				rows[y] += moveTo(p.X-1, y) + "│"
			}
			rows[y] += moveTo(p.X, y) + line
		}
		rows[a.rows-1] += moveTo(p.X, a.rows-1) + a.label(i)
	}
	if a.notice != "" { // 칸이 좁아도 읽을 수 있게 창 너비를 다 쓴다.
		rows[a.rows-1] = moveTo(0, a.rows-1) + "\x1b[7m" + fit(" "+a.notice, a.cols) + ansi.ResetStyle
	}

	p := a.panes[a.focus]
	cursor := p.Screen.CursorPosition()
	return a.paint(rows, p.X+cursor.X, cursor.Y, !p.Screen.CursorHidden(), p.Modes)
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
	for _, mode := range message.SharedModes {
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

// label은 i번째 칸 아래에 붙는 안내다. 선택된 칸은 색을 뒤집어 눈에 띄게 하고,
// 바로 양옆 칸에는 그리로 가는 키를 알려 준다.
func (a *app) label(i int) string {
	style, text := "\x1b[2m", ""
	switch i {
	case a.focus - 1:
		text = " Ctrl+B 떼고 ← 누르면 이 칸으로"
	case a.focus + 1:
		text = " Ctrl+B 떼고 → 누르면 이 칸으로"
	case a.focus:
		style, text = "\x1b[7m", " Ctrl+B 누르면 단축키 안내"
		if a.problem != "" {
			text = " 기록 저장 실패: " + a.problem
		} else if !a.panes[i].Records() {
			text = " 지금 이 칸 · zsh가 아니라 기록 안 함"
		}
	}
	return style + fit(text, a.panes[i].Screen.Width()) + ansi.ResetStyle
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
	commandNext bool       // 방금 Ctrl+B를 눌렀다
	asked       *pane.Pane // 명령이 실행 중인데도 닫을지 물어본 칸
}

// press는 키 입력을 선택된 칸의 셸에 보낸다. Ctrl+B 다음에 온 키 하나만 이 프로그램이 쓴다.
func (k *keyboard) press(data []byte) {
	a := k.app
	if len(data) > 0 {
		a.setNotice("")
	}
	for len(data) > 0 {
		if k.commandNext || a.searching() {
			var key string
			key, data = firstKey(data)
			if k.commandNext {
				k.commandNext = false
				k.command(key)
			} else {
				a.searchKey(key)
			}
			continue
		}
		var text []byte
		text, data, k.commandNext = bytes.Cut(data, []byte(commandKey))
		if len(text) > 0 {
			k.asked = nil // 닫지 않고 다른 키를 눌렀으니, 물어본 것은 없던 일로 한다.
		}
		a.send(text)
	}
	if k.commandNext { // 창 크기가 바뀌어 안내가 지워졌을 때도 여기서 다시 보여 준다.
		a.setNotice(commandGuide)
	}
}

// command는 Ctrl+B 다음에 누른 키를 처리한다. 한글 입력 상태에서 누른 키("ㅜ")와
// Ctrl을 떼지 않고 누른 키(Ctrl+N은 "\x0e")도 같은 키로 받는다.
func (k *keyboard) command(key string) {
	a, asked := k.app, k.asked
	k.asked = nil
	switch key {
	case "\x1b[D", "\x1bOD", "\x1b[1;5D": // ←
		a.moveFocus(-1)
	case "\x1b[C", "\x1bOC", "\x1b[1;5C": // →
		a.moveFocus(+1)
	case "n", "N", "ㅜ", "\x0e":
		a.addPane()
	case "w", "W", "ㅈ", "ㅉ", "\x17":
		k.asked = a.closePane(asked)
	case "/", "\x1f":
		a.mu.Lock()
		a.search, a.drawn = newSearch(a.history), nil
		a.mu.Unlock()
		a.requestDraw()
	case "d", "D", "ㅇ", "\x04":
		select {
		case a.leave <- struct{}{}:
		default:
		}
	case commandKey: // Ctrl+B를 두 번 누르면 셸에 Ctrl+B를 보낸다.
		a.send([]byte(commandKey))
	}
}

func (a *app) setNotice(text string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.notice != text {
		a.notice = text
		a.requestDraw()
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
	var p *pane.Pane
	if len(a.panes) > 0 {
		p = a.panes[a.focus]
	}
	a.mu.Unlock()
	// 셸이 입력을 받지 않으면 여기서 멈춘다. 그동안에도 화면은 그려야 하므로 잠금을 푼 뒤에 쓴다.
	if p != nil && len(data) > 0 {
		p.Write(data)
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
