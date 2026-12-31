package server

import (
	"cmp"
	"fmt"
	"math"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/charmbracelet/x/ansi"

	"exgo/internal/pane"
)

const (
	maxTabs       = 9  // 숫자 키 하나로 고를 수 있는 만큼
	maxPanes      = 2  // 탭 하나에 두는 칸의 수. 더 나누면 Claude의 답변이 잘게 줄바꿈된다.
	minPaneWidth  = 10 // 칸을 나누거나 크기를 바꿀 때 칸마다 남아야 하는 너비
	minPaneHeight = 3  // 위아래로 나눌 때 칸마다 남아야 하는 높이
)

// 탭 줄에 붙는 표시. Claude에게 생긴 일을 알린다.
const (
	alertWorking = "*" // 답하는 중이다. 답변이 끝나거나 중단되면 사라진다.
	alertDone    = "✓" // 답변이 끝났다. 그 탭을 보면 사라진다. 앱에서 이미 보고 있던 탭이면 키를 입력할 때 사라진다.
	alertWaiting = "!" // 허락이나 대답을 기다리거나 오류로 멈췄다. 그 칸에서 대답하면 사라진다.
)

const (
	statusWorking = "작업 중"
	statusFailed  = "오류"
	shiftTab      = "\x1b[Z" // Claude가 파일을 바꾸려고 물을 때, 이번 대화에서는 모두 허락한다는 키다
)

// waitingFor는 Claude가 허락을 기다리는 도구를 보고, 탭에 쓸 짧은 말과 알림에 쓸 말을 정한다.
func waitingFor(tool string) (status, happened string) {
	switch tool {
	case "Edit", "MultiEdit", "Write", "NotebookEdit":
		return "변경 확인", "파일을 바꿔도 되는지 물어봐요"
	case "AskUserQuestion":
		return "질문", "질문에 대한 대답을 기다려요"
	case "ExitPlanMode":
		return "계획 확인", "계획을 확인해 달라고 해요"
	}
	return "허락 요청", "대답을 기다려요"
}

// setAlert는 칸의 표시와 그것을 쓴 말을 함께 바꾼다. 둘이 어긋나지 않게 늘 이것으로 바꾼다.
func setAlert(p *pane.Pane, alert, status string) { p.Alert, p.Status = alert, status }

// answer는 사용자가 그 칸에 입력했을 때 표시를 바꾼다. 허락하면 Claude가 일을 이어서 하는데, 그것을 바로 알려 주는 훅은 없다.
func answer(p *pane.Pane, keys string) (changed bool) {
	switch {
	case keys == "" || len(keys) > 1 && keys[0] == '\x1b' && keys != shiftTab:
		return false // 방향키나 마우스, 창을 눌렀다는 신호는 대답이 아니다. 고르는 중이거나 보러 온 것이다
	case p.Alert == alertDone, p.Alert == alertWaiting && (p.Status == statusFailed || keys == "\x1b" || keys == "\x03"):
		setAlert(p, "", "") // Esc와 Ctrl+C는 거절이라 Claude도 멈춘다
	case p.Alert == alertWaiting && (keys == shiftTab || strings.Contains(keys, "\r") || len(keys) == 1 && keys[0] >= '1' && keys[0] <= '9'):
		setAlert(p, alertWorking, statusWorking)
	default:
		return false // 대답을 글로 적는 중이다
	}
	return true
}

// fullNotice는 탭을 더 만들 수 없을 때 나온다.
var fullNotice = fmt.Sprintf("탭은 %d개까지 만들 수 있어요. 쓰지 않는 탭을 닫아 주세요.", maxTabs)

// zoomedNotice는 크게 보는 동안 두 칸의 배치를 바꾸려고 하면 나온다.
const zoomedNotice = "한 칸만 크게 보는 중이에요. Ctrl+B 떼고 Z로 되돌린 다음 바꾸세요."

// tab은 한 화면에 함께 보이는 칸들이다. 어디에 어떤 칸이 있는지만 알고, 그리는 일은 app의 frame이 한다.
type tab struct {
	panes   []*pane.Pane // 한 개나 두 개
	focus   int          // 키 입력을 받는 칸
	stacked bool         // 두 칸을 위아래로 놓는다. 아니면 좌우로 놓는다.
	ratio   float64      // 두 칸일 때 첫 칸의 몫. 0과 1 사이
	zoomed  bool         // 선택된 칸만 창 전체에 크게 본다. 다른 칸은 가려진 채로 계속 돈다.
	title   string       // 사용자가 지은 이름. 비어 있으면 name을 보여 준다.
	color   string       // 탭의 색. 새 탭은 newColor가 고르고, 사용자가 바꾸거나 없앨 수 있다. 앱에서만 보인다.
}

func (t *tab) focused() *pane.Pane { return t.panes[t.focus] }

// shows는 이 탭을 볼 때 칸이 화면에 보이는지 알려 준다. 크게 보는 동안에는 선택된 칸만 보인다.
func (t *tab) shows(p *pane.Pane) bool { return !t.zoomed || t.focused() == p }

// alert는 이 탭에 붙일 표시다. 칸마다 다르면 사용자가 할 일이 있는 것부터, 곧 기다리는 칸, 끝난 칸, 답하는 칸의 순서로 고른다.
func (t *tab) alert() (mark, status string) {
	for _, want := range []string{alertWaiting, alertDone, alertWorking} {
		for _, p := range t.panes {
			if p.Alert == want {
				return p.Alert, p.Status
			}
		}
	}
	return "", ""
}

// tabColors는 탭에 붙일 수 있는 색이다. 진짜 색은 화면이 밝기에 맞춰 정한다(desktop/frontend/style.css).
var tabColors = []string{"red", "orange", "green", "blue", "purple"}

// maxTitle은 사용자가 지은 이름의 길이다.
const maxTitle = 30

// dress는 사용자가 지은 이름과 고른 색을 탭에 붙인다. 비우면 원래대로 돌아간다. 모르는 색은 없는 것으로 친다.
func (t *tab) dress(title, color string) {
	letters := []rune(strings.TrimSpace(printable(title)))
	t.title = strings.TrimSpace(string(letters[:min(len(letters), maxTitle)]))
	t.color = ""
	if slices.Contains(tabColors, color) {
		t.color = color
	}
}

// newColor는 새 탭에 붙일 색을 무작위로 고른다. 탭끼리 구분되게, 다른 탭이 가장 적게 쓴 색 중에서 고른다.
func newColor(tabs []*tab) string {
	used := map[string]int{}
	for _, t := range tabs {
		used[t.color]++
	}
	colors := slices.Clone(tabColors)
	rand.Shuffle(len(colors), func(i, j int) { colors[i], colors[j] = colors[j], colors[i] })
	return slices.MinFunc(colors, func(a, b string) int { return cmp.Compare(used[a], used[b]) })
}

// label은 탭에 보여 줄 이름이다.
func (t *tab) label() string { return cmp.Or(t.title, t.name()) }

// name은 저절로 정한 탭의 이름이다. 선택된 칸의 폴더와, 실행 중인 프로그램이 있으면 그 이름을 보여 준다.
func (t *tab) name() string {
	p := t.focused()
	name := filepath.Base(p.Folder())
	if running := program(p); running != "" {
		name += "·" + running
	}
	return printable(name)
}

// program은 칸에서 실행 중인 프로그램의 이름이다. 없거나 알 수 없으면 비어 있다.
func program(p *pane.Pane) string {
	for _, word := range strings.Fields(p.Command()) {
		if !strings.Contains(word, "=") && word != "&" { // LANG=ko claude처럼 앞에 붙은 설정과, PowerShell의 실행 기호는 건너뛴다
			return filepath.Base(word)
		}
	}
	return ""
}

// printable은 보이지 않는 글자를 뺀다. 이름에 든 신호가 진짜 터미널로 나가면 안 된다.
func printable(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return -1
	}, text)
}

// ---- 자리 배치 ----

// box는 칸 하나의 자리다. 바로 아래에 안내 줄이 한 줄 붙는다.
type box struct{ x, y, width, height int }

// places는 칸이 count개일 때 저마다의 자리를 정한다. 좌우로 놓으면 사이에 구분선이 한 열 들어가고,
// 위아래로 놓으면 첫 칸의 안내 줄이 구분선을 겸한다.
func places(count int, stacked bool, ratio float64, cols, rows int) []box {
	switch {
	case count < 2:
		return []box{{0, 0, cols, rows - 1}}
	case stacked:
		first, second := split(rows-1, ratio)
		return []box{{0, 0, cols, first}, {0, first + 1, cols, second}}
	}
	first, second := split(cols, ratio)
	return []box{{0, 0, first, rows - 1}, {first + 1, 0, second, rows - 1}}
}

// split은 사이에 한 자리를 비우고 길이를 둘로 나눈다. 아무리 짧아도 한 글자씩은 준다.
func split(length int, ratio float64) (first, second int) {
	room := max(length-3, 0) // 한 글자씩 먼저 주고 남은 길이
	first = 1 + int(math.Round(float64(room)*ratio))
	return first, max(length-1-first, 1)
}

func tooSmall(boxes []box) bool {
	return slices.ContainsFunc(boxes, func(b box) bool { return b.width < minPaneWidth || b.height < minPaneHeight })
}

// top은 탭 줄의 높이다. 탭이 하나면 보여 줄 것이 없어서 숨긴다.
func (a *app) top() int {
	if len(a.tabs) > 1 {
		return 1
	}
	return 0
}

// layout은 모든 탭의 칸을 제자리에 놓는다. 가려진 탭도 맞춰 둬야, 옮겨 갔을 때 바로 볼 수 있다.
// 데스크톱 앱이 보고 있으면 칸의 크기를 앱이 정하므로 건드리지 않는다.
func (a *app) layout() {
	if a.desktop {
		return
	}
	for _, t := range a.tabs {
		if t.zoomed { // 가려진 칸은 그대로 뒀다가, 다시 보일 때 맞춘다.
			b := places(1, false, 0, a.cols, a.rows-a.top())[0]
			t.focused().Place(b.x, a.top()+b.y, b.width, b.height)
			continue
		}
		for i, b := range places(len(t.panes), t.stacked, t.ratio, a.cols, a.rows-a.top()) {
			t.panes[i].Place(b.x, a.top()+b.y, b.width, b.height)
		}
	}
	a.drawn = nil // 자리가 바뀌었으니 전부 다시 그린다.
}

// ---- 탭과 칸을 만들고 없애기 ----

// focused는 키 입력을 받는 칸이다. 마지막 셸이 끝나서 서버도 끝나는 중이면 nil이다.
func (a *app) focused() *pane.Pane {
	if a.active == nil {
		return nil
	}
	return a.active.focused()
}

// find는 칸이 든 탭과 그 칸을 key로 찾는다. 이미 닫힌 칸이면 nil이다.
func (a *app) find(key string) (*tab, *pane.Pane) {
	for _, t := range a.tabs {
		for _, p := range t.panes {
			if p.Key == key {
				return t, p
			}
		}
	}
	return nil, nil
}

// folder는 새 칸이 시작할 폴더다. 지금 칸에서 cd로 옮겨 간 곳을 따라간다.
func (a *app) folder() string {
	if p := a.focused(); p != nil {
		if folder := p.Folder(); folder != "" {
			return folder
		}
	}
	return a.directory
}

// openTab은 folder에서 시작하는 새 탭을 맨 뒤에 만들고, 그 탭으로 옮겨 간다. 잠근 채로 부른다.
func (a *app) openTab(folder string) error {
	p, err := pane.New(a.cols, a.rows-1-min(len(a.tabs), 1), folder, a.hooks)
	if err != nil {
		return err
	}
	t := &tab{panes: []*pane.Pane{p}, ratio: 0.5, color: newColor(a.tabs)}
	a.tabs = append(a.tabs, t)
	a.activate(t)
	a.layout()
	go a.watch(p, folder)
	return nil
}

func (a *app) addTab() {
	a.mu.Lock()
	defer a.mu.Unlock()
	defer a.requestDraw()
	if a.active == nil {
		return
	}
	if len(a.tabs) == maxTabs {
		a.notice = fullNotice
		return
	}
	if err := a.openTab(a.folder()); err != nil {
		a.notice = "새 탭을 만들지 못했어요: " + err.Error()
	}
}

// selectTab은 number번째 탭으로 옮겨 간다. 탭 줄에 보이는 대로 1부터 센다.
func (a *app) selectTab(number int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	defer a.requestDraw()
	if number > len(a.tabs) {
		a.notice = fmt.Sprintf("%d번 탭은 없어요. 새 탭은 Ctrl+B 떼고 T", number)
		return
	}
	if t := a.tabs[number-1]; t != a.active {
		a.activate(t)
	}
}

// activate는 t를 보여 준다. 끝난 답변은 이제 볼 수 있으니 표시를 지운다. 기다리는 표시는 답할 때까지 둔다.
func (a *app) activate(t *tab) {
	a.previous, a.active, a.drawn = a.active, t, nil
	a.see()
}

// see는 지금 보이는 칸에서 답변이 끝났다는 표시를 지운다.
func (a *app) see() {
	for _, p := range a.active.panes {
		if p.Alert == alertDone && a.active.shows(p) {
			setAlert(p, "", "")
		}
	}
}

// addPane은 지금 탭을 둘로 나누고, 새 칸을 선택한다.
func (a *app) addPane() {
	a.mu.Lock()
	defer a.mu.Unlock()
	defer a.requestDraw()
	t := a.active
	if t == nil {
		return
	}
	if len(t.panes) == maxPanes {
		a.notice = "한 탭에는 칸을 2개까지 둬요. 새 탭은 Ctrl+B 떼고 T"
		return
	}
	cols, rows := a.cols, a.rows-a.top()
	if a.desktop { // 앱이 곧 알맞은 크기를 알려 준다. 그때까지 쓸 크기다.
		cols, rows = t.focused().Screen.Width(), t.focused().Screen.Height()+1
	}
	boxes := places(maxPanes, t.stacked, 0.5, cols, rows)
	if tooSmall(boxes) {
		a.notice = "창이 작아서 나눌 수 없어요. 창을 키우거나 Ctrl+B 떼고 T로 새 탭을 만드세요."
		return
	}
	folder := a.folder()
	p, err := pane.New(boxes[1].width, boxes[1].height, folder, a.hooks)
	if err != nil {
		a.notice = "새 칸을 만들지 못했어요: " + err.Error()
		return
	}
	t.panes = append(t.panes, p)
	t.focus, t.ratio = 1, 0.5
	a.layout()
	go a.watch(p, folder)
}

// turn은 두 칸을 좌우로 놓았으면 위아래로, 위아래로 놓았으면 좌우로 바꾼다.
func (a *app) turn() {
	a.mu.Lock()
	defer a.mu.Unlock()
	defer a.requestDraw()
	t := a.active
	switch {
	case t == nil:
	case len(t.panes) < 2:
		a.notice = "칸이 하나뿐이에요. Ctrl+B 떼고 N으로 나눈 다음 바꾸세요."
	case t.zoomed:
		a.notice = zoomedNotice
	case !a.desktop && tooSmall(places(2, !t.stacked, 0.5, a.cols, a.rows-a.top())):
		a.notice = "창이 작아서 바꿀 수 없어요. 창을 키워 주세요."
	default:
		t.stacked, t.ratio = !t.stacked, 0.5
		a.layout()
	}
}

// zoom은 선택된 칸만 창 전체에 크게 보거나, 다시 두 칸을 함께 본다.
func (a *app) zoom() {
	a.mu.Lock()
	defer a.mu.Unlock()
	defer a.requestDraw()
	t := a.active
	if t == nil {
		return
	}
	if len(t.panes) < 2 {
		a.notice = "칸이 하나뿐이라 이미 가장 크게 보고 있어요."
		return
	}
	t.zoomed = !t.zoomed
	a.layout()
	a.see()
}

// remove는 셸이 끝난 칸을 없앤다. 탭의 마지막 칸이면 탭도 없앤다.
func (a *app) remove(p *pane.Pane) {
	a.mu.Lock()
	defer a.mu.Unlock()
	t, _ := a.find(p.Key)
	t.panes = slices.DeleteFunc(t.panes, func(other *pane.Pane) bool { return other == p })
	t.focus, t.zoomed = 0, false
	if len(t.panes) == 0 {
		a.removeTab(t)
	}
	if a.active == nil {
		close(a.done)
		return
	}
	a.layout()
	a.see()
	a.requestDraw()
}

// removeTab은 빈 탭을 없앤다. 보고 있던 탭이면 직전에 보던 탭으로 돌아간다.
func (a *app) removeTab(t *tab) {
	i := slices.Index(a.tabs, t)
	a.tabs = slices.Delete(a.tabs, i, i+1)
	if a.active == t {
		next := a.previous
		a.active = nil
		if !slices.Contains(a.tabs, next) && len(a.tabs) > 0 {
			next = a.tabs[max(i-1, 0)]
		}
		if len(a.tabs) > 0 {
			a.activate(next)
		}
	}
	if a.previous == t {
		a.previous = nil
	}
}

func (a *app) moveFocus(step int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if t := a.active; t != nil {
		t.focus = min(max(t.focus+step, 0), len(t.panes)-1)
		if t.zoomed { // 크게 보는 채로 다른 칸을 보여 준다
			a.layout()
			a.see()
		}
	}
	a.requestDraw()
}

// ---- 크기 조절 ----

// enlarge는 선택된 칸을 키운다. step이 음수면 줄인다. 바뀐 만큼은 옆 칸이 내주거나 가져간다.
func (a *app) enlarge(step int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	defer a.requestDraw()
	t := a.active
	if t == nil || len(t.panes) < 2 {
		a.notice = "칸이 하나뿐이라 크기를 바꿀 수 없어요."
		return
	}
	if t.zoomed {
		a.notice = zoomedNotice
		return
	}
	length, least := a.divided()
	amount := 2 * step // 글자는 높이가 너비의 두 배쯤이라, 너비는 두 글자씩 바꾼다.
	if t.stacked {
		amount = step
	}
	if t.focus == 1 {
		amount = -amount
	}
	first, _ := split(length, t.ratio)
	next := max(min(first+amount, length-1-least), least)
	if (next-first)*amount <= 0 {
		a.notice = "더 줄일 수 없어요."
		if step > 0 {
			a.notice = "더 키울 수 없어요. 옆 칸이 이미 가장 작아요."
		}
		return
	}
	a.divide(next)
}

// divided는 두 칸이 나눠 갖는 길이와, 칸마다 남아야 하는 길이다.
func (a *app) divided() (length, least int) {
	if a.active.stacked {
		return a.rows - a.top() - 1, minPaneHeight
	}
	return a.cols, minPaneWidth
}

// divide는 첫 칸의 길이를 first로 바꾼다. split의 계산을 거꾸로 해서 비율로 적어 두므로,
// 창 크기를 바꿨다가 되돌리면 똑같이 돌아온다.
func (a *app) divide(first int) {
	length, _ := a.divided()
	a.active.ratio = float64(first-1) / float64(length-3)
	a.layout()
}

// equalize는 두 칸의 크기를 똑같이 맞춘다.
func (a *app) equalize() {
	a.mu.Lock()
	defer a.mu.Unlock()
	defer a.requestDraw()
	switch {
	case a.active == nil:
	case a.active.zoomed:
		a.notice = zoomedNotice
	default:
		a.active.ratio = 0.5
		a.layout()
	}
}

// ---- 탭 줄 ----

// tabLine은 맨 윗줄에 보여 줄 탭들이다. 탭이 많으면 이름을 줄여서 모두 보이게 한다.
func (a *app) tabLine() string {
	var line strings.Builder
	used := 0
	a.tabEnds = nil
	for i, t := range a.tabs {
		alert, _ := t.alert()
		text := fmt.Sprintf(" %d%s %s ", i+1, alert, t.label())
		width := min(ansi.StringWidth(text), a.cols/len(a.tabs))
		used += width
		a.tabEnds = append(a.tabEnds, used)
		style := "\x1b[2m"
		switch {
		case t == a.active:
			style = "\x1b[7m"
		case alert == alertWaiting:
			style = "\x1b[1;33m"
		case alert == alertDone:
			style = "\x1b[1;32m"
		}
		line.WriteString(style + fit(text, width) + ansi.ResetStyle)
	}
	hint := "Ctrl+B 떼고 숫자 "
	if room := a.cols - used; room > ansi.StringWidth(hint) {
		return line.String() + "\x1b[2m" + strings.Repeat(" ", room-ansi.StringWidth(hint)) + hint + ansi.ResetStyle
	}
	return line.String() + strings.Repeat(" ", a.cols-used)
}
