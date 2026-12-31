package server

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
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
	commandKey = "\x02" // Ctrl+B. 이 키 다음에 누른 키는 셸이 아니라 이 프로그램이 받는다.

	// commandGuide는 Ctrl+B를 누르면 맨 아랫줄에 나온다. macOS가 Ctrl+←와 Ctrl+→를 가로채서
	// 이 프로그램까지 오지 않으므로, 손을 떼라는 말을 맨 앞에 둔다.
	commandGuide = "Ctrl 떼고 ←→ 이동, T 새 탭, N 나누기, W 닫기, U 위로, / 검색, D 나가기, ? 전체"
	// resizeGuide는 크기를 조절하는 동안 맨 아랫줄에 나온다.
	resizeGuide = "크기 조절: → ↓ 크게, ← ↑ 작게, = 똑같이, Enter 끝내기"
	// scrollGuide는 올려 보는 동안, selectGuide는 여러 줄을 고르는 동안 맨 아랫줄에 나온다.
	scrollGuide = "↑↓ 한 줄 · U D 한 쪽 · Space 여러 줄 고르기 · Enter 복사 · Esc 끝내기"
	selectGuide = "↑↓ U D 더 고르기 · Enter 고른 줄 복사 · Esc 고르기 취소"
	// rollGuide는 휠로 올려 보는 동안, dragGuide는 마우스로 고르는 동안 나온다.
	rollGuide = "지난 화면이에요. 휠을 내리거나 아무 키나 누르면 돌아가요."
	dragGuide = "손을 떼면 복사돼요. 끄는 동안 휠을 굴리면 더 길게 고를 수 있어요."
	// fullScreenGuide는 화면 전체를 쓰는 프로그램(Claude, vim)의 칸에서 나온다. 지나간 글은 그 프로그램만 갖고 있다.
	fullScreenGuide = "지난 글은 Esc 누르고 fn+↑ · ↑↓ 줄 · Space 여러 줄 고르기 · Enter 복사"
	// secretGuide는 시크릿 모드를 켜면 나온다. 다른 프로그램이 따로 남기는 기록까지 막아 준다고 오해하면 안 된다.
	secretGuide = "시크릿: exGo에는 저장하지 않아요. Claude와 zsh가 따로 남기는 기록은 그대로예요."
	// greeting은 Claude 대화를 처음 기록하게 됐을 때 한 번 나온다.
	greeting = "명령과 Claude 대화를 이 컴퓨터에만 저장해요. 보려면 Ctrl+B 떼고 /"
	// unavailableGreeting은 기록 파일을 열지 못한 채 켜졌을 때 나온다.
	unavailableGreeting = "기록 파일을 열지 못해서, 기록하지 않고 켰어요. 이유는 Ctrl+B 떼고 /"
)

// errNotYet은 기록에 문제가 생긴 것이 아니라 아직 만들지 않았다는 뜻이다. 윈도우의 PowerShell에는 zsh의 훅(hooks.zsh)에 해당하는 것이 없다.
var errNotYet = errors.New("윈도우에서는 아직 명령과 Claude 대화를 기록하지 않아요. 셸과 Claude는 평소처럼 쓸 수 있어요.")

// app은 칸들을 갖고 있으면서 키 입력을 나눠 주고 화면을 합쳐 그린다.
type app struct {
	mu         sync.Mutex // 여러 고루틴이 아래 값들을 함께 쓰므로, 한 번에 하나만 만지게 한다.
	tabs       []*tab
	active     *tab  // 보고 있는 탭. 모든 셸이 끝났으면 nil
	previous   *tab  // 직전에 보던 탭
	tabEnds    []int // 탭 줄에 그린 탭들이 끝나는 열. 어느 탭을 눌렀는지 알아낼 때 쓴다.
	mouse      bool  // 마우스를 받는다. 끄면 터미널 앱이 원래 하던 대로 쓴다.
	cols, rows int
	drawn      []string // 지난번에 그린 줄들. 달라진 줄만 다시 그리려고 기억한다.
	search     *search  // 검색 화면. 닫혀 있으면 nil
	help       *help    // 단축키 화면. 닫혀 있으면 nil
	problem    string   // 기록을 저장하지 못한 이유
	notice     string   // 다음 키를 누를 때까지 맨 아랫줄에 보여 줄 말

	greeting string // 접속한 창에 한 번만 보여 줄 말

	dir         string // 기록 폴더. 배치도 여기에 적어 둔다
	savedLayout string // 마지막으로 적어 둔 배치. serve의 반복문만 만진다.

	// 아래는 데스크톱 앱이 보고 있을 때만 쓴다. desktop.go가 맡는다.
	desktop   bool             // 데스크톱 앱이 보고 있다. 화면을 합쳐 그리지 않는다
	feeds     map[string]*feed // 칸마다 앱에 보낼 출력. 열쇠는 Pane.Key
	ready     bool             // 앱이 지난번에 보낸 출력을 다 그렸다
	sentState string           // 마지막으로 보낸 탭과 칸의 모습
	news      []message.News   // 앱에 알릴 Claude의 소식

	hooks       pane.Hooks       // 칸을 만들 때 넘겨준다
	directory   string           // 첫 셸이 시작하는 폴더
	history     *history.History // 기록 파일. 열지 못했으면 nil이다
	unavailable error            // 기록 파일을 열지 못한 이유
	changed     chan struct{}    // 다시 그릴 것이 생겼다
	leave       chan struct{}    // 사용자가 화면만 닫으려고 한다
	done        chan struct{}    // 모든 셸이 끝났다
}

func newApp(dir string, cols, rows int) (*app, error) {
	directory, _ := os.Getwd() // 폴더가 지워졌으면 알 수 없다. 그래도 셸은 띄운다.
	a := &app{dir: dir, directory: directory, mouse: true, changed: make(chan struct{}, 1), leave: make(chan struct{}, 1), done: make(chan struct{})}
	if err := a.startRecording(dir); err != nil { // 기록하지 못해도 셸은 쓸 수 있어야 한다.
		a.unavailable = err
		a.greeting = unavailableGreeting
		if err == errNotYet {
			a.greeting = err.Error()
		}
	}
	a.setSize(cols, rows)
	if saved, ok := readLayout(dir); ok {
		err := a.restore(saved)
		if err == nil {
			return a, nil
		}
		fmt.Fprintln(os.Stderr, "지난번 배치를 되살리지 못해서 새로 시작해요:", err)
	}
	if err := a.openTab(directory); err != nil {
		return nil, err
	}
	return a, nil
}

// startRecording은 dir의 기록 파일을 열고, 셸과 Claude가 하는 일을 알려 주게 준비한다.
// 실패하면 history가 nil로 남고, 아무것도 기록하지 않는다. 문제가 있는 기록 파일은 고치거나 지우지 않는다.
func (a *app) startRecording(dir string) error {
	var err error
	if runtime.GOOS == "windows" { // 기록하지 않아도 탭의 Claude 표시는 나와야 한다
		if a.hooks.Claude, err = claude.Install(dir); err != nil {
			a.hooks.Claude = ""
			fmt.Fprintln(os.Stderr, "Claude의 상태를 알 준비를 하지 못했어요:", err)
		}
		a.hooks.Hook = claude.HookPath(dir)
		return errNotYet
	}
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

// watch는 셸이 끝날 때까지 출력을 읽어 화면 표에 적고, 이 칸의 세션과 명령을 저장한다. directory는 셸이 시작한 폴더다.
func (a *app) watch(p *pane.Pane, directory string) {
	session := &history.Session{Directory: directory, StartedAt: time.Now()}
	a.save(p, session, nil)
	buf := make([]byte, 32*1024)
	for {
		n, err := p.Read(buf)
		a.mu.Lock()
		commands := p.Update(buf[:n])
		if (p.Alert == alertWaiting || p.Alert == alertWorking) && p.Records() && !p.Running() {
			setAlert(p, "", "") // Claude가 꺼졌다. 기록하지 않는 칸(윈도우)에서는 hooks.ps1이 Closed로 알려 준다
		}
		a.feed(p, buf[:n])
		if later := write(p, p.Prepared()); later != nil {
			go later() // 셸은 받은 글자를 다시 출력한다. 여기서 기다리면 그 출력을 읽을 수 없어서 서로 멈춘다.
		}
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

// hearClaude는 칸 안의 Claude가 보낸 소식을 받는다. 보고 있지 않은 탭의 일이면 탭 줄에 표시하고 한 번 알린다.
func (a *app) hearClaude(news *message.Claude) {
	a.mu.Lock()
	t, p := a.find(news.Pane)
	if p == nil {
		a.mu.Unlock()
		return
	}
	p.Talk(news.Conversation)
	happened, seen := "", t == a.active && t.shows(p)
	switch news.Event {
	case message.Asked:
		setAlert(p, alertWorking, statusWorking)
	case message.Answered:
		happened = "답변을 마쳤어요"
		setAlert(p, alertDone, "완료")
		if seen && !a.desktop { // 앱은 창이 뒤에 가려져 있을 수 있어서, 보고 있던 탭에도 남긴다
			setAlert(p, "", "")
		}
	case message.Waiting:
		var status string
		status, happened = waitingFor(news.Tool)
		setAlert(p, alertWaiting, status)
	case message.Failed:
		happened = "오류로 멈췄어요"
		setAlert(p, alertWaiting, statusFailed)
	case message.Stopped, message.Closed:
		setAlert(p, "", "")
	}
	if happened != "" && a.desktop {
		a.news = append(a.news, message.News{Pane: p.Key, Tab: t.name(), Text: "Claude가 " + happened, Waiting: news.Event != message.Answered})
	}
	if happened != "" && !seen && a.notice == "" {
		number := slices.Index(a.tabs, t) + 1
		a.notice = fmt.Sprintf("%d번 탭의 Claude가 %s. 보려면 Ctrl+B 떼고 %d", number, happened, number)
		if t == a.active { // 옆 칸을 크게 보느라 가려져 있다
			a.notice = fmt.Sprintf("가려진 칸의 Claude가 %s. 보려면 Ctrl+B 떼고 Z", happened)
		}
	}
	a.mu.Unlock()
	a.requestDraw()
	if news.Event == message.Asked || news.Event == message.Answered {
		a.saveClaude(news)
	}
}

// saveClaude는 칸 안의 Claude가 알려 준 질문이나 답변을 그 칸의 세션으로 저장한다.
func (a *app) saveClaude(news *message.Claude) {
	if a.history == nil {
		return // 다른 때 켠 서버의 훅이 남아 있어도 여기서 멈춘다
	}
	turn := &history.Turn{Conversation: news.Conversation, Prompt: news.Prompt, Directory: news.Directory}
	a.mu.Lock()
	_, p := a.find(news.Pane)
	if p == nil || p.Private() { // 모르는 칸이면 시크릿 모드였는지 알 수 없으니 저장하지 않는다.
		a.mu.Unlock()
		return
	}
	turn.SessionID = p.Session
	a.mu.Unlock()

	var err error
	if news.Event == message.Answered {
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

// closePane은 선택된 칸의 셸을 끝낸다. 칸은 셸이 끝난 것을 본 watch가 없앤다.
// 명령이 실행 중이면 끝내지 않고 물어본 다음, 물어본 칸을 돌려준다. 이미 물어본 칸(asked)이면 바로 끝낸다.
func (a *app) closePane(asked *pane.Pane) *pane.Pane {
	a.mu.Lock()
	defer a.mu.Unlock()
	p := a.focused()
	if p == nil {
		return nil
	}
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
	p := a.focused()
	if p == nil {
		return
	}
	p.SetPrivate(!p.Private())
	switch {
	case a.unavailable == errNotYet:
		a.notice = errNotYet.Error()
	case !p.Records():
		a.notice = "이 칸은 zsh가 아니라서 원래 기록하지 않아요."
	case p.Private():
		a.notice = secretGuide
	default:
		a.notice = "시크릿 모드를 껐어요. 지금부터 다시 기록해요."
	}
}

// ---- 창 크기 ----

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

// setSize는 창이 아무리 낮아도, 위아래로 나눈 칸 한 줄씩과 안내 줄 둘, 탭 줄이 들어가게 한다.
func (a *app) setSize(cols, rows int) {
	a.cols, a.rows = cols, max(rows, 5)
}

// ---- 합쳐 그리기 ----

func (a *app) requestDraw() {
	select {
	case a.changed <- struct{}{}:
	default: // 이미 신호가 가 있으면, 곧 한 번에 그려진다.
	}
}

// join은 새로 접속한 창에 맞춰, 처음부터 전부 다시 그리게 한다.
func (a *app) join(desktop bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.desktop, a.drawn = desktop, nil
	a.startFeeds()
	a.layout()
	a.requestDraw()
}

// frame은 보고 있는 탭의 화면 표를 한 화면으로 합쳐서, 지난번과 달라진 줄만 그리는 신호를 만든다.
func (a *app) frame() []byte {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.active == nil {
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
	if a.top() > 0 {
		rows[0] = moveTo(0, 0) + a.tabLine()
	}
	for i, p := range a.active.panes {
		if !a.active.shows(p) {
			continue
		}
		lines := strings.Split(p.Screen.Render(), "\n")
		if p.Scroll != nil {
			lines = p.Scroll.Draw()
		}
		for y, line := range lines {
			y += p.Y
			if p.X > 0 {
				rows[y] += moveTo(p.X-1, y) + "│"
			}
			rows[y] += moveTo(p.X, y) + line
		}
		below := p.Y + p.Screen.Height()
		rows[below] += moveTo(p.X, below) + a.label(i)
	}
	p := a.focused()
	guide := a.notice
	if guide == "" && p.Scroll != nil {
		guide = scrollHelp(p)
	}
	if guide != "" { // 칸이 좁아도 읽을 수 있게 창 너비를 다 쓴다.
		rows[a.rows-1] = moveTo(0, a.rows-1) + "\x1b[7m" + fit(" "+guide, a.cols) + ansi.ResetStyle
	}

	cursor := p.Screen.CursorPosition()
	return a.paint(rows, p.X+cursor.X, p.Y+cursor.Y, p.Scroll == nil && !p.Screen.CursorHidden(), p.Modes)
}

// scrollHelp는 올려 보는 동안 맨 아랫줄에 보여 줄, 지금 누를 수 있는 키다.
func scrollHelp(p *pane.Pane) string {
	switch {
	case p.Scroll.Dragging():
		return dragGuide
	case !p.Scroll.ByLine:
		return rollGuide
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
	// 창 전체를 쓰는 화면에서는 옆 칸의 글자가 섞일 일이 없으니, 터미널 앱에서 바로 끌어서 복사하게 둔다.
	if a.mouse && a.search == nil && a.help == nil {
		out.WriteString(ansi.SetMode(message.MouseModes...))
	} else {
		out.WriteString(ansi.ResetMode(message.MouseModes...))
	}
	out.WriteString(moveTo(x, y))
	if showCursor {
		out.WriteString(ansi.ShowCursor)
	}
	out.WriteString(ansi.ResetModeSynchronizedOutput)
	return out.Bytes()
}

// label은 보고 있는 탭의 i번째 칸 아래에 붙는 안내다. 선택된 칸은 색을 뒤집어 눈에 띄게 하고,
// 다른 칸에는 그리로 가는 키를 알려 준다.
func (a *app) label(i int) string {
	t := a.active
	p, width := t.panes[i], t.panes[i].Screen.Width()
	arrow := [2]string{"←", "→"}[i]
	if t.stacked {
		arrow = [2]string{"↑", "↓"}[i]
	}
	style, text := "\x1b[2m", " Ctrl+B 떼고 "+arrow+" 누르면 이 칸으로"
	if i == t.focus {
		style, text = "\x1b[7m", " Ctrl+B 누르면 단축키 안내"
		if a.unavailable != nil {
			text = " 기록 안 됨 · 이유는 Ctrl+B 떼고 /"
		} else if a.problem != "" {
			text = " 기록 저장 실패 · 이유는 Ctrl+B 떼고 /"
		} else if !p.Records() {
			text = " 지금 이 칸 · zsh가 아니라 기록 안 함"
		} else if p.Private() {
			text = " 이 칸은 기록 안 함"
		}
	}
	if i != t.focus && p.Scroll != nil {
		text = " 지난 화면이에요"
	}
	if p.Private() {
		text = " 시크릿 ·" + text
	}
	if t.zoomed {
		text = strings.TrimRight(" 크게 보는 중(Z) "+t.panes[1-i].Alert, " ") + " ·" + text
	}
	text = ansi.Truncate(text, width, "…")
	filler := " "
	if t.stacked && i == 0 && !t.zoomed { // 아래 칸과의 구분선을 겸한다
		filler = "─"
	}
	return style + text + strings.Repeat(filler, width-ansi.StringWidth(text)) + ansi.ResetStyle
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
	pointer     pointer
}

// press는 창에서 들어온 것을 처리한다. 키 입력 사이에 마우스 신호가 섞여 온다.
func (k *keyboard) press(data []byte) {
	for {
		keys, m, rest := k.pointer.cut(data)
		if len(keys) > 0 || m == nil {
			k.typed(keys)
		}
		if m == nil {
			return
		}
		k.point(*m)
		data = rest
	}
}

// typed는 키 입력을 선택된 칸의 셸에 보낸다. Ctrl+B 다음에 온 키 하나만 이 프로그램이 쓴다.
func (k *keyboard) typed(data []byte) {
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
		k.app.enlarge(step)
		return true
	}
	if key == "=" {
		k.app.equalize()
		return true
	}
	k.resizing = false
	return key == "\r" || key == "\x1b"
}

// arrow는 ←와 ↑면 -1, →와 ↓면 +1, 다른 키면 0을 돌려준다. 칸이 둘뿐이라 어느 쪽으로 놓여 있든 뜻이 같다.
func arrow(key string) int {
	switch key {
	case "\x1b[D", "\x1bOD", "\x1b[1;5D", "\x1b[A", "\x1bOA":
		return -1
	case "\x1b[C", "\x1bOC", "\x1b[1;5C", "\x1b[B", "\x1bOB":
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
	case "1", "2", "3", "4", "5", "6", "7", "8", "9":
		a.selectTab(int(key[0] - '0'))
	case "m", "M", "ㅡ":
		a.toggleMouse()
	case "t", "T", "ㅅ", "ㅆ", "\x14":
		a.addTab()
	case "s", "S", "ㄴ", "\x13":
		a.turn()
	case "z", "Z", "ㅋ", "\x1a":
		a.zoom()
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

// coverKey는 검색이나 단축키 화면에서 누른 키를 처리한다. 검색 화면이 부탁한 일 중에 다른 프로그램을
// 기다려야 하는 것은 잠금을 푼 뒤에 한다.
func (a *app) coverKey(key string) {
	a.mu.Lock()
	defer a.requestDraw()
	if a.help != nil && a.help.key(key) {
		a.help, a.drawn = nil, nil
	}
	s := a.search
	if s == nil {
		a.mu.Unlock()
		return
	}
	if s.key(key) {
		a.search, a.drawn = nil, nil
	}
	text, again := s.copying, s.again
	s.copying, s.again = "", nil
	var later func()
	if again != nil {
		later, s.message = a.doAgain(*again)
	}
	a.mu.Unlock()

	if later != nil {
		later()
	}
	if text != "" {
		message, _ := copyText(text)
		a.mu.Lock()
		s.message = message
		a.mu.Unlock()
	}
}

// conversationID는 Claude가 정하는 대화 번호의 모양이다. 셸에 적을 글자라서 다른 것이 섞이면 쓰지 않는다.
var conversationID = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z-]*$`)

// resumeCommand는 대화를 이어 가는 명령이다. 번호가 이상하면 비어 있다.
func resumeCommand(conversation string) string {
	if !conversationID.MatchString(conversation) {
		return ""
	}
	return "claude --resume " + conversation
}

// doAgain은 검색 화면에서 고른 기록을 칸에서 이어 하게 준비한다. 명령을 프롬프트에 적기만 하고, 실행은 사용자가 한다.
// 하지 못하면 검색 화면을 그대로 두고 이유(problem)를 돌려준다. 잠근 채로 부르고, 돌려준 일(later)은 잠금을 푼 뒤에 한다.
func (a *app) doAgain(e history.Entry) (later func(), problem string) {
	p := a.focused()
	if p == nil {
		return nil, "" // 서버가 끝나는 중이다
	}
	var command, directory string
	if e.Turn != nil {
		if t, open := a.talking(e.Turn.Conversation); open != nil {
			t.focus = slices.Index(t.panes, open)
			a.activate(t)
			a.layout() // 크게 보던 탭이면 보이는 칸이 바뀔 수 있다
			a.search, a.notice = nil, "이 대화는 아직 켜져 있어서, 그 칸으로 왔어요."
			return nil, ""
		}
		if command = resumeCommand(e.Turn.Conversation); command == "" {
			return nil, "대화 번호를 알 수 없어서 이어 갈 수 없어요."
		}
		var err error
		if directory, err = a.history.DirectoryOf(e.Turn.Conversation); err != nil {
			return nil, "대화한 폴더를 찾지 못했어요: " + err.Error()
		}
	} else {
		command, directory = e.Command.Text, e.Command.Directory
	}

	if e.Turn != nil || !p.AtPrompt() { // 하던 일이 있는 칸은 건드리지 않는다
		if len(a.tabs) == maxTabs {
			return nil, fullNotice
		}
		if err := a.openTab(directory); err != nil {
			return nil, "새 탭을 만들지 못했어요: " + err.Error()
		}
		p = a.focused()
	}
	a.search, a.drawn = nil, nil
	p.Scroll = nil // 올려 보던 칸이면 적은 명령이 보이지 않는다
	if !p.Records() {
		a.notice = "zsh가 아니라서 명령을 적어 두지 못했어요."
		return nil, ""
	}
	a.notice = "명령을 적어 뒀어요. 실행하려면 Enter를 누르세요."
	if _, err := os.Stat(directory); e.Turn != nil && err != nil { // 엉뚱한 폴더의 파일을 고치게 될 수 있으니 알린다
		a.notice = "대화한 폴더가 없어져서 다른 폴더에서 열었어요. 그래도 이으려면 Enter를 누르세요."
	}
	p.Prepare(command)
	return write(p, p.Prepared()), "" // 새 칸이면 아직 준비가 안 됐으니 watch가 적는다
}

// talking은 이 대화를 나누는 Claude가 켜져 있는 칸을 찾는다. 없으면 nil이다.
func (a *app) talking(conversation string) (*tab, *pane.Pane) {
	for _, t := range a.tabs {
		for _, p := range t.panes {
			if conversation != "" && p.Conversation() == conversation {
				return t, p
			}
		}
	}
	return nil, nil
}

// ---- 올려 보기 ----

func (a *app) startScroll() {
	a.mu.Lock()
	defer a.mu.Unlock()
	p := a.focused()
	if p == nil {
		return
	}
	if p.Scroll == nil {
		p.StartScroll()
	}
	if !p.Scroll.ByLine {
		p.Scroll.StartLines()
	}
	p.Scroll.Page(-1)
	a.requestDraw()
}

// scrolling은 선택된 칸에서 줄을 고르는 중이라 키를 셸에 보내면 안 되는지 알려 준다. 휠로 보기만 할 때는 아니다.
func (a *app) scrolling() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	p := a.focused()
	return p != nil && p.Scroll != nil && p.Scroll.ByLine
}

// scrollKey는 올려 보는 동안 누른 키를 처리한다. 정해 둔 키가 아니면 무시한다. 셸로 보내면
// 보이지 않는 곳에 글자가 입력된다.
func (a *app) scrollKey(key string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	p := a.focused()
	if p == nil || p.Scroll == nil {
		return // 그사이 칸이 닫혔거나 창 크기가 바뀌었다
	}
	defer a.requestDraw()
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
	p := a.focused()
	if p == nil || p.Scroll == nil {
		a.mu.Unlock()
		return
	}
	text := p.Scroll.Text()
	a.mu.Unlock()
	if text == "" {
		a.setNotice("빈 줄이라 복사할 글자가 없어요.")
		return
	}
	if a.copy(text) {
		a.mu.Lock()
		p.Scroll = nil
		a.mu.Unlock()
		a.requestDraw()
	}
}

// copy는 글자를 복사하고 결과를 안내 줄에 알린다. 잠금을 푼 채로 부른다.
func (a *app) copy(text string) (copied bool) {
	message, copied := copyText(text)
	a.setNotice(message)
	return copied
}

// copyText는 글자를 맥의 클립보드에 넣고, 사용자에게 보여 줄 결과를 돌려준다. 다른 프로그램을 기다리느라 멈출 수 있다.
// 터미널에 부탁하는 방법(OSC 52)은 맥의 기본 터미널이 받지 않는다.
func copyText(text string) (message string, copied bool) {
	cmd := exec.Command("pbcopy")
	cmd.Env = append(os.Environ(), "LC_ALL=en_US.UTF-8") // 없으면 한글이 깨질 수 있다
	cmd.Stdin = strings.NewReader(text)
	if err := cmd.Run(); err != nil {
		return "복사하지 못했어요: " + err.Error(), false
	}
	return fmt.Sprintf("%d줄을 복사했어요. ⌘V로 붙여 넣으세요.", strings.Count(text, "\n")+1), true
}

func (a *app) send(data []byte) {
	a.mu.Lock()
	p := a.focused()
	if p != nil && answer(p, string(data)) {
		a.requestDraw()
	}
	if p != nil && len(data) > 0 && p.Scroll != nil { // 휠로 올려 보다가 입력하면 지금 화면으로 돌아온다
		p.Scroll = nil
		a.requestDraw()
		if string(data) == "\x1b" { // 돌아오려고 누른 Esc다
			data = nil
		}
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
