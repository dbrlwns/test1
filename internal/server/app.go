package server

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"

	"exgo/internal/claude"
	"exgo/internal/history"
	"exgo/internal/message"
	"exgo/internal/pane"
)

const (
	startPanes   = 2      // 처음에 만드는 칸의 수
	minPaneWidth = 10     // 새 칸을 만들거나 크기를 바꿀 때 칸마다 남아야 하는 너비. 더 좁으면 안내 줄의 단축키도 보이지 않는다.
	resizeStep   = 2      // 크기 조절에서 방향키를 한 번 누를 때 바뀌는 너비
	commandKey   = "\x02" // Ctrl+B. 이 키 다음에 누른 키는 셸이 아니라 이 프로그램이 받는다.

	// commandGuide는 Ctrl+B를 누르면 맨 아랫줄에 나온다. macOS가 Ctrl+←와 Ctrl+→를 가로채서
	// 이 프로그램까지 오지 않으므로, 손을 떼라는 말을 맨 앞에 둔다.
	commandGuide = "Ctrl 떼고 ←→ 이동, N 새 칸, W 닫기, U 올려 보기, / 검색, D 화면만 닫기, ? 전체"
	// resizeGuide는 크기를 조절하는 동안 맨 아랫줄에 나온다.
	resizeGuide = "크기 조절: → 넓게, ← 좁게, = 모두 똑같이, Enter 끝내기"
	// scrollGuide는 올려 보는 동안, selectGuide는 여러 줄을 고르는 동안 맨 아랫줄에 나온다.
	scrollGuide = "↑↓ 한 줄 · U D 한 쪽 · Space 여러 줄 고르기 · Enter 복사 · Esc 끝내기"
	selectGuide = "↑↓ U D 더 고르기 · Enter 고른 줄 복사 · Esc 고르기 취소"
	// fullScreenGuide는 화면 전체를 쓰는 프로그램(Claude, vim)의 칸에서 나온다. 지나간 글은 그 프로그램만 갖고 있다.
	fullScreenGuide = "지난 글은 Esc 누르고 fn+↑ · ↑↓ 줄 · Space 여러 줄 고르기 · Enter 복사"
	// secretGuide는 시크릿 모드를 켜면 나온다. 다른 프로그램이 따로 남기는 기록까지 막아 준다고 오해하면 안 된다.
	secretGuide = "시크릿: exGo에는 저장하지 않아요. Claude와 zsh가 따로 남기는 기록은 그대로예요."
	// greeting은 Claude 대화를 처음 기록하게 됐을 때 한 번 나온다.
	greeting = "명령과 Claude 대화를 이 컴퓨터에만 저장해요. 보려면 Ctrl+B 떼고 /"
	// unavailableGreeting은 기록 파일을 열지 못한 채 켜졌을 때 나온다.
	unavailableGreeting = "기록 파일을 열지 못해서, 기록하지 않고 켰어요. 이유는 Ctrl+B 떼고 /"
)

// app은 칸들을 갖고 있으면서 키 입력을 나눠 주고 화면을 합쳐 그린다.
type app struct {
	mu         sync.Mutex // 여러 고루틴이 아래 값들을 함께 쓰므로, 한 번에 하나만 만지게 한다.
	panes      []*pane.Pane
	focus      int // 키 입력을 받는 칸
	cols, rows int
	drawn      []string // 지난번에 그린 줄들. 달라진 줄만 다시 그리려고 기억한다.
	search     *search  // 검색 화면. 닫혀 있으면 nil
	help       *help    // 단축키 화면. 닫혀 있으면 nil
	problem    string   // 기록을 저장하지 못한 이유
	notice     string   // 다음 키를 누를 때까지 맨 아랫줄에 보여 줄 말

	greeting string // 접속한 창에 한 번만 보여 줄 말

	hooks       pane.Hooks       // 칸을 만들 때 넘겨준다
	directory   string           // 셸이 시작하는 폴더
	history     *history.History // 기록 파일. 열지 못했으면 nil이다
	unavailable error            // 기록 파일을 열지 못한 이유
	changed     chan struct{}    // 다시 그릴 것이 생겼다
	leave       chan struct{}    // 사용자가 화면만 닫으려고 한다
	done        chan struct{}    // 모든 셸이 끝났다
}

func newApp(dir string, cols, rows int) (*app, error) {
	directory, _ := os.Getwd() // 폴더가 지워졌으면 알 수 없다. 그래도 셸은 띄운다.
	a := &app{directory: directory, changed: make(chan struct{}, 1), leave: make(chan struct{}, 1), done: make(chan struct{})}
	if err := a.startRecording(dir); err != nil { // 기록하지 못해도 셸은 쓸 수 있어야 한다.
		a.unavailable = err
		a.greeting = unavailableGreeting
	}
	a.setSize(cols, rows)
	for _, width := range split(a.cols, equalShares(startPanes)) {
		p, err := pane.New(width, a.rows-1, a.hooks)
		if err != nil {
			return nil, err
		}
		p.Share = 1
		a.panes = append(a.panes, p)
	}
	a.layout()
	for _, p := range a.panes {
		go a.watch(p)
	}
	return a, nil
}

// startRecording은 dir의 기록 파일을 열고, 셸과 Claude가 하는 일을 알려 주게 준비한다.
// 실패하면 history가 nil로 남고, 아무것도 기록하지 않는다. 문제가 있는 기록 파일은 고치거나 지우지 않는다.
func (a *app) startRecording(dir string) error {
	var err error
	// 기록 파일을 열지 못해도 이것은 있어야, 명령이 실행 중인 칸을 닫기 전에 물어볼 수 있다. 그래서 먼저 한다.
	if a.hooks.Zsh, err = pane.InstallHooks(dir); err != nil {
		return err
	}
	records, err := history.Open(dir)
	if err != nil {
		return err
	}
	if err := records.CloseLeftovers(); err != nil {
		records.Close()
		return err
	}
	a.history = records

	if a.hooks.Claude, err = claude.Install(dir); err != nil { // 대화를 기록하지 못해도 명령은 기록한다.
		a.hooks.Claude = ""
		a.greeting = "Claude 대화를 기록할 준비를 하지 못했어요: " + err.Error()
	} else if records.NewTurns {
		a.greeting = greeting
	}
	return nil
}

// watch는 셸이 끝날 때까지 출력을 읽어 화면 표에 적고, 이 칸의 세션과 명령을 저장한다.
func (a *app) watch(p *pane.Pane) {
	session := &history.Session{Directory: a.directory, StartedAt: time.Now()}
	a.save(p, session, nil)
	buf := make([]byte, 32*1024)
	for {
		n, err := p.Read(buf)
		a.mu.Lock()
		commands := p.Update(buf[:n])
		a.mu.Unlock()
		a.save(p, session, commands) // 저장하는 동안 화면이 멈추지 않도록 잠금을 푼 뒤에 한다.
		a.requestDraw()
		if err != nil {
			break // 셸이 끝났다
		}
	}
	a.mu.Lock()
	commands := p.Stop()
	a.mu.Unlock()
	session.EndedAt = time.Now()
	a.save(p, session, commands) // 마지막 칸을 빼면 서버가 끝나므로, 그 전에 저장한다.

	a.remove(p) // 정리하기 전에 목록에서 뺀다. 그래야 닫힌 칸의 크기를 다른 고루틴이 바꾸려고 하지 않는다.
	p.Close()
}

// save는 칸의 세션과 명령을 저장한다. 세션은 막 열렸거나, 닫혔거나, 전에 저장하지 못했을 때만 저장한다.
func (a *app) save(p *pane.Pane, session *history.Session, commands []*history.Command) {
	if a.history == nil {
		return
	}
	saveSession := session.ID == 0 || !session.EndedAt.IsZero()
	if !saveSession && len(commands) == 0 {
		return
	}
	var err error
	if saveSession {
		err = a.history.SaveSession(session)
	}
	for _, c := range commands {
		c.SessionID = session.ID
		err = errors.Join(err, a.history.Save(c))
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	p.Session = session.ID
	a.setProblem(err)
}

// setProblem은 저장한 결과를 안내 줄에 알린다. 저장이 다시 되면 지난 오류는 지운다. 잠근 채로 부른다.
func (a *app) setProblem(err error) {
	a.problem = ""
	if err != nil {
		a.problem = fmt.Sprintf("%s (%s)", strings.ReplaceAll(err.Error(), "\n", ", "), a.history.Path())
	}
}

// saveClaude는 칸 안의 Claude가 알려 준 질문이나 답변을 그 칸의 세션으로 저장한다.
func (a *app) saveClaude(news *message.Claude) {
	if a.history == nil {
		return // 다른 때 켠 서버의 훅이 남아 있어도 여기서 멈춘다
	}
	turn := &history.Turn{Conversation: news.Conversation, Prompt: news.Prompt, Directory: news.Directory}
	a.mu.Lock()
	i := slices.IndexFunc(a.panes, func(p *pane.Pane) bool { return p.Key == news.Pane })
	if i < 0 || a.panes[i].Private() { // 모르는 칸이면 시크릿 모드였는지 알 수 없으니 저장하지 않는다.
		a.mu.Unlock()
		return
	}
	turn.SessionID = a.panes[i].Session
	a.mu.Unlock()

	var err error
	if news.Answered {
		turn.Answer, turn.AnsweredAt = news.Text, time.Now()
		err = a.history.Answer(turn)
	} else {
		turn.Question, turn.AskedAt = news.Text, time.Now()
		err = a.history.Ask(turn)
	}
	a.mu.Lock()
	a.setProblem(err)
	a.mu.Unlock()
	a.requestDraw()
}

// addPane은 선택된 칸의 오른쪽에 새 칸을 만들고, 그 칸을 선택한다.
func (a *app) addPane() {
	a.mu.Lock()
	defer a.mu.Unlock()
	defer a.requestDraw()
	if len(a.panes) == 0 {
		return // 마지막 셸이 끝나서 서버도 끝나는 중이다
	}
	i := a.focus + 1
	// 새 칸은 평균만큼 갖고, 나머지 칸은 지금 비율대로 조금씩 좁아진다.
	shares := a.shares()
	total := 0.0
	for _, share := range shares {
		total += share
	}
	shares = slices.Insert(shares, i, total/float64(len(shares)))
	widths := split(a.cols, shares)
	if slices.Min(widths) < minPaneWidth { // 좁혀 둔 칸 때문에 자리가 없으면, 모두 똑같이 나눠 본다.
		shares = equalShares(len(shares))
		widths = split(a.cols, shares)
	}
	if slices.Min(widths) < minPaneWidth {
		a.notice = "창이 좁아서 칸을 더 만들 수 없어요. 창을 넓히거나 다른 칸을 닫아 주세요."
		return
	}
	p, err := pane.New(widths[i], a.rows-1, a.hooks)
	if err != nil {
		a.notice = "새 칸을 만들지 못했어요: " + err.Error()
		return
	}
	a.panes = slices.Insert(a.panes, i, p)
	a.focus = i
	a.setShares(shares)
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

// toggleSecret은 선택된 칸의 시크릿 모드를 켜고 끈다.
func (a *app) toggleSecret() {
	a.mu.Lock()
	defer a.mu.Unlock()
	defer a.requestDraw()
	if len(a.panes) == 0 {
		return
	}
	p := a.panes[a.focus]
	p.SetPrivate(!p.Private())
	switch {
	case !p.Records():
		a.notice = "이 칸은 zsh가 아니라서 원래 기록하지 않아요."
	case p.Private():
		a.notice = secretGuide
	default:
		a.notice = "시크릿 모드를 껐어요. 지금부터 다시 기록해요."
	}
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

// greet은 처음 접속한 창에 알릴 말이 있으면 보여 준다. 한 번 보여 준 말은 다시 나오지 않는다.
func (a *app) greet() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.greeting != "" {
		a.notice, a.greeting = a.greeting, ""
		a.requestDraw()
	}
}

// setSize는 창이 아무리 낮아도 칸 한 줄과 안내 줄은 들어가게 한다.
func (a *app) setSize(cols, rows int) {
	a.cols, a.rows = cols, max(rows, 2)
}

// layout은 칸들을 왼쪽부터 나란히 놓는다. 맨 아래 한 줄은 안내 줄로 남긴다.
func (a *app) layout() {
	x := 0
	for i, width := range split(a.cols, a.shares()) {
		a.panes[i].Place(x, width, a.rows-1)
		x += width + 1
	}
	a.drawn = nil // 자리가 바뀌었으니 전부 다시 그린다.
}

// widen은 선택된 칸을 넓힌다. step이 음수면 좁힌다. 바뀐 만큼은 옆 칸이 내주거나 가져간다.
func (a *app) widen(step int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	defer a.requestDraw()
	if len(a.panes) < 2 {
		a.notice = "칸이 하나뿐이라 크기를 바꿀 수 없어요."
		return
	}
	widths := split(a.cols, a.shares())
	// 오른쪽 칸들과 먼저 주고받고, 오른쪽에 없으면 왼쪽 칸들과 주고받는다. 둘 다 가까운 칸부터 본다.
	var others []int
	for i := a.focus + 1; i < len(widths); i++ {
		others = append(others, i)
	}
	for i := a.focus - 1; i >= 0; i-- {
		others = append(others, i)
	}
	giver, taker := a.focus, others[0]
	if step > 0 {
		giver, taker = others[0], a.focus
		for _, i := range others {
			if widths[i] > minPaneWidth {
				giver = i
				break
			}
		}
	}
	amount := min(max(step, -step), widths[giver]-minPaneWidth)
	if amount <= 0 {
		a.notice = "더 넓힐 수 없어요. 다른 칸이 이미 가장 좁아요."
		if step < 0 {
			a.notice = "더 좁힐 수 없어요."
		}
		return
	}
	widths[giver] -= amount
	widths[taker] += amount
	shares := make([]float64, len(widths))
	for i, width := range widths {
		shares[i] = float64(width - 1) // split이 칸마다 한 글자를 먼저 주므로, 그만큼 뺀다.
	}
	a.setShares(shares)
	a.layout()
}

// equalize는 모든 칸의 너비를 똑같이 맞춘다.
func (a *app) equalize() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.setShares(equalShares(len(a.panes)))
	a.layout()
	a.requestDraw()
}

func (a *app) shares() []float64 {
	shares := make([]float64, len(a.panes))
	for i, p := range a.panes {
		shares[i] = p.Share
	}
	return shares
}

func (a *app) setShares(shares []float64) {
	for i, p := range a.panes {
		p.Share = shares[i]
	}
}

func equalShares(n int) []float64 {
	return slices.Repeat([]float64{1}, n)
}

// split은 창 너비를 몫(shares)의 비율대로 나눈다. 칸과 칸 사이에는 구분선이 한 열씩 들어간다.
// 창이 아무리 좁아도 칸마다 최소 한 글자는 들어가도록, 한 글자씩 먼저 주고 남은 너비를 나눈다.
func split(cols int, shares []float64) []int {
	n := len(shares)
	room := float64(max(cols-(n-1)-n, 0))
	total := 0.0
	for _, share := range shares {
		total += share
	}
	widths := make([]int, n)
	sum, end := 0.0, 0
	for i, share := range shares {
		sum += share
		// 칸마다 따로 반올림하면 합이 창 너비와 어긋날 수 있어서, 끝나는 자리를 반올림한다.
		next := int(math.Round(room * sum / total))
		widths[i] = 1 + next - end
		end = next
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
		lines, cursor := a.search.draw(a.cols, a.rows)
		return a.paintLines(lines, cursor, true)
	}
	if a.help != nil {
		return a.paintLines(a.help.draw(a.cols, a.rows), 0, false)
	}

	rows := make([]string, a.rows)
	rows[a.rows-1] = moveTo(0, a.rows-1) + ansi.EraseEntireLine // 구분선 자리까지 쓰는 notice가 남지 않게 한다.
	for i, p := range a.panes {
		lines := strings.Split(p.Screen.Render(), "\n")
		if p.Scroll != nil {
			lines = p.Scroll.Draw()
		}
		for y, line := range lines {
			if i > 0 {
				rows[y] += moveTo(p.X-1, y) + "│"
			}
			rows[y] += moveTo(p.X, y) + line
		}
		rows[a.rows-1] += moveTo(p.X, a.rows-1) + a.label(i)
	}
	p := a.panes[a.focus]
	guide := a.notice
	if guide == "" && p.Scroll != nil {
		guide = scrollHelp(p)
	}
	if guide != "" { // 칸이 좁아도 읽을 수 있게 창 너비를 다 쓴다.
		rows[a.rows-1] = moveTo(0, a.rows-1) + "\x1b[7m" + fit(" "+guide, a.cols) + ansi.ResetStyle
	}

	cursor := p.Screen.CursorPosition()
	return a.paint(rows, p.X+cursor.X, cursor.Y, p.Scroll == nil && !p.Screen.CursorHidden(), p.Modes)
}

// scrollHelp는 올려 보는 동안 맨 아랫줄에 보여 줄, 지금 누를 수 있는 키다.
func scrollHelp(p *pane.Pane) string {
	switch {
	case p.Scroll.Selecting():
		return selectGuide
	case p.Screen.IsAltScreen():
		return fullScreenGuide
	}
	return scrollGuide
}

// paintLines는 칸 대신 창 전체를 쓰는 화면(검색, 단축키)을 그린다. 커서는 첫 줄에 놓는다.
func (a *app) paintLines(lines []string, cursor int, showCursor bool) []byte {
	for y := range lines {
		lines[y] = moveTo(0, y) + lines[y]
	}
	return a.paint(lines, cursor, 0, showCursor, nil)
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
		if a.unavailable != nil {
			text = " 기록 안 됨 · 이유는 Ctrl+B 떼고 /"
		} else if a.problem != "" {
			text = " 기록 저장 실패 · 이유는 Ctrl+B 떼고 /"
		} else if !a.panes[i].Records() {
			text = " 지금 이 칸 · zsh가 아니라 기록 안 함"
		} else if a.panes[i].Private() {
			text = " 이 칸은 기록 안 함"
		}
	}
	if a.panes[i].Private() {
		text = " 시크릿 ·" + text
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
	resizing    bool       // 크기를 조절하는 중이라, 방향키를 셸에 보내지 않는다
	asked       *pane.Pane // 명령이 실행 중인데도 닫을지 물어본 칸
}

// press는 키 입력을 선택된 칸의 셸에 보낸다. Ctrl+B 다음에 온 키 하나만 이 프로그램이 쓴다.
func (k *keyboard) press(data []byte) {
	a := k.app
	if len(data) > 0 {
		a.setNotice("")
	}
	for len(data) > 0 {
		if k.resizing {
			if key, rest := firstKey(data); k.resizeKey(key) {
				data = rest
			}
			continue
		}
		if k.commandNext || a.covered() || a.scrolling() {
			var key string
			key, data = firstKey(data)
			switch {
			case k.commandNext:
				k.commandNext = false
				k.command(key)
			case a.covered():
				a.coverKey(key)
			case key == commandKey: // 한 칸을 올려 둔 채로 옆 칸에서 일할 수 있어야 한다.
				k.commandNext = true
			case key == "\r":
				a.copyScroll()
			default:
				a.scrollKey(key)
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
	if k.resizing {
		a.setDefaultNotice(resizeGuide) // 더 넓힐 수 없다는 말이 있으면 그 말을 남겨 둔다.
	}
}

// resizeKey는 크기를 조절하는 동안 누른 키를 처리한다. 조절과 상관없는 키면 조절을 끝내고 false를
// 돌려준다. 그 키는 평소처럼 셸로 가므로, 끝내는 것을 잊고 명령을 입력해도 글자가 사라지지 않는다.
func (k *keyboard) resizeKey(key string) (used bool) {
	if step := arrow(key); step != 0 {
		k.app.widen(step * resizeStep)
		return true
	}
	if key == "=" {
		k.app.equalize()
		return true
	}
	k.resizing = false
	return key == "\r" || key == "\x1b"
}

// arrow는 ←면 -1, →면 +1, 다른 키면 0을 돌려준다.
func arrow(key string) int {
	switch key {
	case "\x1b[D", "\x1bOD", "\x1b[1;5D":
		return -1
	case "\x1b[C", "\x1bOC", "\x1b[1;5C":
		return +1
	}
	return 0
}

// vertical은 ↑와 PageUp이면 음수, ↓와 PageDown이면 양수, 다른 키면 0을 돌려준다. 크기는 넘길 줄 수다.
func vertical(key string) int {
	switch key {
	case "\x1b[A", "\x1bOA":
		return -1
	case "\x1b[B", "\x1bOB":
		return +1
	case "\x1b[5~":
		return -10
	case "\x1b[6~":
		return +10
	}
	return 0
}

// command는 Ctrl+B 다음에 누른 키를 처리한다. 한글 입력 상태에서 누른 키("ㅜ")와
// Ctrl을 떼지 않고 누른 키(Ctrl+N은 "\x0e")도 같은 키로 받는다.
func (k *keyboard) command(key string) {
	a, asked := k.app, k.asked
	k.asked = nil
	if step := arrow(key); step != 0 {
		a.moveFocus(step)
		return
	}
	switch key {
	case "n", "N", "ㅜ", "\x0e":
		a.addPane()
	case "w", "W", "ㅈ", "ㅉ", "\x17":
		k.asked = a.closePane(asked)
	case "p", "P", "ㅔ", "ㅖ", "\x10":
		a.toggleSecret()
	case "r", "R", "ㄱ", "ㄲ", "\x12":
		k.resizing = true
	case "u", "U", "ㅕ", "\x15", "[": // [는 tmux에서 쓰는 키다
		a.startScroll()
	case "?":
		a.mu.Lock()
		a.help, a.drawn = &help{}, nil
		a.mu.Unlock()
		a.requestDraw()
	case "/", "\x1f":
		a.mu.Lock()
		a.search, a.drawn = newSearch(a.history, a.unavailable, a.problem), nil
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

// setDefaultNotice는 보여 주고 있는 말이 없을 때만 text를 보여 준다.
func (a *app) setDefaultNotice(text string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.notice == "" {
		a.notice = text
		a.requestDraw()
	}
}

// covered는 창 전체를 쓰는 화면(검색, 단축키)이 칸들을 가리고 있는지 알려 준다.
func (a *app) covered() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.search != nil || a.help != nil
}

func (a *app) coverKey(key string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.search != nil && a.search.key(key) {
		a.search, a.drawn = nil, nil
	}
	if a.help != nil && a.help.key(key) {
		a.help, a.drawn = nil, nil
	}
	a.requestDraw()
}

// ---- 올려 보기 ----

func (a *app) startScroll() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.panes) == 0 {
		return
	}
	if p := a.panes[a.focus]; p.Scroll == nil {
		p.StartScroll()
	} else {
		p.Scroll.Page(-1)
	}
	a.requestDraw()
}

// scrolling은 선택된 칸을 올려 보는 중인지 알려 준다.
func (a *app) scrolling() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.panes) > 0 && a.panes[a.focus].Scroll != nil
}

// scrollKey는 올려 보는 동안 누른 키를 처리한다. 정해 둔 키가 아니면 무시한다. 셸로 보내면
// 보이지 않는 곳에 글자가 입력된다.
func (a *app) scrollKey(key string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.panes) == 0 || a.panes[a.focus].Scroll == nil {
		return // 그사이 칸이 닫혔거나 창 크기가 바뀌었다
	}
	defer a.requestDraw()
	p := a.panes[a.focus]
	switch s := p.Scroll; key {
	case "\x1b[A", "\x1bOA":
		s.Move(-1)
	case "\x1b[B", "\x1bOB":
		s.Move(+1)
	case "u", "U", "ㅕ", "\x15", "\x1b[5~":
		s.Page(-1)
	case "d", "D", "ㅇ", "\x04", "\x1b[6~":
		s.Page(+1)
	case " ":
		s.Select(!s.Selecting())
	case "\x1b", "\x03", "q", "Q", "ㅂ":
		if s.Selecting() {
			s.Select(false)
		} else {
			p.Scroll = nil
		}
	}
}

// copyScroll은 고른 줄을 복사하고 올려 보기를 끝낸다. 복사하지 못했으면 고른 것을 그대로 둔다.
func (a *app) copyScroll() {
	a.mu.Lock()
	if len(a.panes) == 0 || a.panes[a.focus].Scroll == nil {
		a.mu.Unlock()
		return
	}
	p := a.panes[a.focus]
	text := p.Scroll.Text()
	a.mu.Unlock()
	if text == "" {
		a.setNotice("빈 줄이라 복사할 글자가 없어요.")
		return
	}
	if err := copyText(text); err != nil { // 다른 프로그램을 기다리므로 잠금을 푼 채로 한다
		a.setNotice("복사하지 못했어요: " + err.Error())
		return
	}
	a.mu.Lock()
	p.Scroll = nil
	a.mu.Unlock()
	a.setNotice(fmt.Sprintf("%d줄을 복사했어요. ⌘V로 붙여 넣으세요.", strings.Count(text, "\n")+1))
}

// copyText는 글자를 맥의 클립보드에 넣는다. 터미널에 부탁하는 방법(OSC 52)은 맥의 기본 터미널이 받지 않는다.
func copyText(text string) error {
	cmd := exec.Command("pbcopy")
	cmd.Env = append(os.Environ(), "LC_ALL=en_US.UTF-8") // 없으면 한글이 깨질 수 있다
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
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
