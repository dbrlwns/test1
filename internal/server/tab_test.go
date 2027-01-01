package server

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"charm.land/cvt"
	"github.com/charmbracelet/x/ansi"

	"ttyl/internal/message"
	"ttyl/internal/pane"
)

// window는 서버가 보낸 그림을 진짜 터미널처럼 보여 준다.
type window struct {
	app    *app
	screen *cvt.Emulator
}

func openWindow(a *app) *window {
	return &window{a, cvt.NewEmulator(a.cols, a.rows)}
}

func (w *window) lines() []string {
	w.screen.Write(w.app.frame())
	return strings.Split(ansi.Strip(w.screen.Render()), "\n")
}

// silent는 셸 대신 쓰는 프로그램이다. 입력을 기다리기만 하고 프롬프트를 쓰지 않아서, 화면에 show로 쓴 글자만 남는다.
const silent = "/bin/cat"

// show는 칸 안의 프로그램이 출력한 것처럼 글자를 쓴다.
func show(a *app, p *pane.Pane, text string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	p.Update([]byte(text))
}

func TestTabs(t *testing.T) {
	a := startOne(t, t.TempDir(), silent, 80)
	keys := keyboard{app: a}
	first := a.active
	if height := first.panes[0].Screen.Height(); height != 23 {
		t.Errorf("탭이 하나면 탭 줄이 없어야 하는데 칸의 높이가 %d", height)
	}
	keys.press([]byte(commandKey + "t"))
	keys.press([]byte(commandKey + "t" + commandKey + "n"))
	third := a.active
	if len(a.tabs) != 3 || len(third.panes) != 2 {
		t.Fatalf("탭 %d개, 세 번째 탭의 칸 %d개", len(a.tabs), len(third.panes))
	}
	for _, tab := range a.tabs { // 가려진 탭의 칸도 크기가 맞아야 한다
		if height := tab.panes[0].Screen.Height(); height != 22 {
			t.Errorf("탭 줄이 있을 때 칸의 높이가 %d", height)
		}
	}

	w := openWindow(a)
	show(a, first.panes[0], "in the first")
	show(a, third.panes[0], "in the third")
	if lines := w.lines(); !strings.Contains(lines[1], "in the third") || !strings.HasPrefix(lines[0], " 1 ") {
		t.Errorf("탭 줄과 세 번째 탭이 보여야 하는데 %q, %q", lines[0], lines[1])
	}
	keys.press([]byte(commandKey + "1"))
	if lines := w.lines(); !strings.Contains(lines[1], "in the first") || strings.Contains(strings.Join(lines, ""), "│") {
		t.Errorf("첫 탭만 보여야 하는데 %q", lines[1])
	}

	// 닫으면 번호가 아니라 직전에 보던 탭으로 돌아간다.
	keys.press([]byte(commandKey + "3" + commandKey + "2" + commandKey + "w"))
	waitFor(t, "탭이 닫혀야 한다", func() bool { return tabCount(a) == 2 })
	if a.active != third || a.tabs[0] != first {
		t.Error("두 번째 탭을 닫으면 직전에 보던 세 번째 탭으로 돌아가야 한다")
	}
	keys.press([]byte(commandKey + "3"))
	if a.active != third || !strings.Contains(a.notice, "3번 탭은 없어요") {
		t.Errorf("없는 탭이면 알려 줘야 하는데 %q", a.notice)
	}

	for range maxTabs {
		keys.press([]byte(commandKey + "t"))
	}
	if len(a.tabs) != maxTabs || !strings.Contains(a.notice, "9개까지") {
		t.Errorf("탭이 %d개, 알림이 %q", len(a.tabs), a.notice)
	}
	for _, cols := range []int{200, 80, 30, 9} { // 좁아도 탭 줄이 창을 넘치거나 모자라면 안 된다
		a.resize(cols, 24)
		if width := ansi.StringWidth(a.tabLine()); width != cols {
			t.Errorf("너비 %d인 창의 탭 줄 너비가 %d", cols, width)
		}
	}
}

// 보고 있지 않은 탭에서 칸이 닫혀도, 보고 있던 탭은 그대로여야 한다.
func TestHiddenTabCloses(t *testing.T) {
	a := startOne(t, t.TempDir(), "/bin/sh", 80)
	hidden := a.active.panes[0]
	a.addTab()
	seen := a.active
	hidden.Write([]byte("exit\r"))
	waitFor(t, "가려진 탭이 닫혀야 한다", func() bool { return tabCount(a) == 1 })
	if a.active != seen || seen.panes[0].Screen.Height() != 23 {
		t.Error("보고 있던 탭이 남고, 탭 줄이 있던 자리까지 써야 한다")
	}
}

func TestStackedPanes(t *testing.T) {
	a := startShell(t, silent, 80)
	keys := keyboard{app: a}
	heights := func(when string, want ...int) {
		t.Helper()
		for i, p := range a.active.panes {
			if p.Screen.Height() != want[i] || p.Screen.Width() != 80 {
				t.Errorf("%s: %d번째 칸이 %dx%d, 기대한 높이 %d", when, i, p.Screen.Width(), p.Screen.Height(), want[i])
			}
		}
	}
	keys.press([]byte(commandKey + "s"))
	heights("위아래로 바꾼 뒤", 11, 11) // 11 + 안내 줄 + 11 + 안내 줄 = 24
	show(a, a.active.panes[0], "above")
	show(a, a.active.panes[1], "below")
	w := openWindow(a)
	lines := w.lines()
	if !strings.HasPrefix(lines[0], "above") || !strings.HasPrefix(lines[12], "below") || strings.Contains(strings.Join(lines, ""), "│") {
		t.Errorf("위 칸은 첫 줄, 아래 칸은 열셋째 줄에서 시작해야 한다: %q", lines)
	}
	if !strings.HasSuffix(lines[11], "──") || !strings.Contains(lines[23], "↓") {
		t.Errorf("위 칸의 안내 줄이 구분선을 겸하고, 아래 칸은 ↓를 알려야 한다: %q, %q", lines[11], lines[23])
	}
	keys.press([]byte(commandKey + "\x1b[B"))
	w.lines()
	if y := w.screen.CursorPosition().Y; a.active.focus != 1 || y != 12 {
		t.Errorf("↓로 아래 칸을 고르면 커서도 거기 있어야 하는데 %d번째 줄", y)
	}

	keys.press([]byte(commandKey + "r\x1b[B\x1b[B"))
	heights("아래 칸을 두 번 키운 뒤", 9, 13)
	a.resize(80, 48)
	a.resize(80, 24)
	heights("창을 키웠다가 되돌린 뒤", 9, 13)
	keys.press([]byte(strings.Repeat("\x1b[B", 30)))
	heights("끝까지 키운 뒤", minPaneHeight, 22-minPaneHeight)
	keys.press([]byte("\r" + commandKey + "s"))
	expectWidths(t, a, "좌우로 되돌린 뒤", 40, 39)

	a.resize(80, 2*minPaneHeight+1)
	keys.press([]byte(commandKey + "s"))
	if a.active.stacked || a.notice == "" {
		t.Error("낮은 창에서는 위아래로 바꾸지 않고 이유를 알려야 한다")
	}
	for _, size := range [][2]int{{1, 1}, {3, 5}, {80, 24}} { // 아무리 작은 창이라도 탈이 없어야 한다
		a.active.stacked = true
		a.resize(size[0], size[1])
		a.frame()
	}
}

// 새 칸과 새 탭은 지금 칸에서 cd로 옮겨 간 폴더에서 시작하고, 탭 이름에도 그 폴더가 나온다.
func TestNewPaneFollowsFolder(t *testing.T) {
	t.Setenv("LC_ALL", "en_US.UTF-8") // 없으면 /bin/sh가 한글 입력을 받지 못한다
	a := startOne(t, t.TempDir(), "/bin/sh", 80)
	folder, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	folder = filepath.Join(folder, "한글 폴더")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	a.send([]byte("cd '" + folder + "'\r"))
	waitFor(t, "폴더를 옮겨야 한다", func() bool { return a.active.panes[0].Folder() == folder })
	a.addPane()
	if got := a.focused().Folder(); got != folder {
		t.Errorf("새 칸의 폴더가 %q", got)
	}
	a.addTab()
	if got := a.focused().Folder(); got != folder {
		t.Errorf("새 탭의 폴더가 %q", got)
	}
	if line := ansi.Strip(a.tabLine()); !strings.Contains(line, "1 한글 폴더 ") {
		t.Errorf("탭 이름에 폴더가 보여야 하는데 %q", line)
	}
	if err := os.Remove(folder); err != nil {
		t.Fatal(err)
	}
	a.addTab()
	if tabCount(a) != 3 {
		t.Errorf("폴더가 지워졌어도 새 탭은 열려야 하는데 알림이 %q", a.notice)
	}
}

// 보고 있지 않은 탭의 Claude에게 생긴 일은 탭 줄에 남아 있어야 한다.
func TestClaudeAlerts(t *testing.T) {
	a := startZsh(t)
	hidden, other := a.active.panes[0], a.active.panes[1]
	for _, p := range []*pane.Pane{hidden, other} { // claude가 켜져 있는 칸을 흉내 낸다. 실행 중이 아니면 셸이 출력할 때 표시가 지워진다
		p.Write([]byte("X=1 sleep 100\r"))
	}
	waitFor(t, "두 칸에서 명령이 실행돼야 한다", func() bool {
		a.mu.Lock()
		defer a.mu.Unlock()
		return hidden.Running() && other.Running()
	})
	keys := keyboard{app: a}
	hear := func(p *pane.Pane, event message.Event) {
		a.hearClaude(&message.Claude{Pane: p.Key, Event: event, Prompt: "1"})
	}
	check := func(when, want string) {
		t.Helper()
		if got, _ := a.tabs[0].alert(); got != want {
			t.Errorf("%s: 표시가 %q, 기대한 값 %q", when, got, want)
		}
	}

	hear(hidden, message.Answered)
	check("보고 있는 탭의 답변", "")
	keys.press([]byte(commandKey + "t"))
	hear(hidden, message.Answered)
	check("가려진 탭의 답변", alertDone)
	if line := ansi.Strip(a.tabLine()); !strings.HasPrefix(line, " 1✓ ") || !strings.Contains(line, "·sleep ") {
		t.Errorf("탭 줄이 %q", line)
	}
	if !strings.Contains(a.notice, "1번 탭의 Claude가 답변을 마쳤어요") {
		t.Errorf("알림이 %q", a.notice)
	}
	hear(other, message.Waiting)
	check("허락이 답변보다 먼저다", alertWaiting)
	hear(other, message.Asked)
	check("다시 답하기 시작하면", alertDone)
	keys.press([]byte(commandKey + "1"))
	check("그 탭을 보면 끝난 표시는 사라지고, 옆 칸은 아직 답하는 중이다", alertWorking)
	hear(other, message.Stopped)
	check("옆 칸도 멈추면", "")

	hear(hidden, message.Waiting)
	keys.press([]byte(commandKey + "2" + commandKey + "1"))
	check("보기만 하고 답하지 않으면", alertWaiting)
	keys.press([]byte("1"))
	check("허락하면 이어서 일한다", alertWorking)
	hear(hidden, message.Stopped)
	check("중단하면", "")
	hear(hidden, message.Failed)
	check("오류로 멈추면", alertWaiting)
	a.mu.Lock()
	setAlert(hidden, alertWorking, statusWorking)
	a.mu.Unlock()
	hidden.Write([]byte("\x03"))
	waitFor(t, "claude가 꺼지면 표시도 사라져야 한다", func() bool {
		a.mu.Lock()
		defer a.mu.Unlock()
		return hidden.Alert == ""
	})
	a.hearClaude(&message.Claude{Pane: "닫힌 칸", Event: message.Waiting}) // 탈이 없어야 한다
}

// 앱에서는 보고 있는 탭에도 Claude가 무엇을 하는지 나와야 한다. zsh가 없는 윈도우에서도 돈다.
func TestClaudeStatus(t *testing.T) {
	a := startOne(t, t.TempDir(), "/bin/sh", 80)
	a.mu.Lock()
	a.desktop = true
	a.startFeeds()
	p := a.active.panes[0]
	a.mu.Unlock()
	d := desk{app: a}
	check := func(when, alert, status string) {
		t.Helper()
		a.mu.Lock()
		defer a.mu.Unlock()
		if tab := a.state().Tabs[0]; tab.Alert != alert || tab.Status != status || tab.Panes[0].Status != status {
			t.Errorf("%s: 표시가 %+v, 기대한 값 %q %q", when, tab, alert, status)
		}
	}
	hear := func(event message.Event, tool string) {
		a.hearClaude(&message.Claude{Pane: p.Key, Event: event, Tool: tool, Prompt: "1"})
	}
	press := func(keys string) { d.do(message.Action{Do: "input", Pane: p.Key, Text: keys}) }

	hear(message.Asked, "")
	check("질문하면", alertWorking, "작업 중")
	press("x")
	check("답하는 동안 입력해도", alertWorking, "작업 중")
	hear(message.Waiting, "Edit")
	check("파일을 바꾸려고 하면", alertWaiting, "변경 확인")
	press("\x1b[B")
	press("\x1b[I")
	check("방향키나 창을 눌렀다는 신호는 대답이 아니다", alertWaiting, "변경 확인")
	d.do(message.Action{Do: "focus", Pane: p.Key})
	press("\x1b[<0;3;3M")
	check("칸을 고르느라 누른 것은 대답이 아니다", alertWaiting, "변경 확인")
	press("\x1b[<0;3;3M")
	check("선택지를 누르면", alertWorking, "작업 중")
	hear(message.Waiting, "Edit")
	press("1")
	check("허락하면", alertWorking, "작업 중")
	hear(message.Waiting, "AskUserQuestion")
	check("질문을 받으면", alertWaiting, "질문")
	press("글")
	check("대답을 적는 동안", alertWaiting, "질문")
	press("\r")
	check("대답하면", alertWorking, "작업 중")
	hear(message.Waiting, "Bash")
	check("명령을 허락받으려고 하면", alertWaiting, "허락 요청")
	press("\x1b")
	check("거절하면", "", "")
	hear(message.Asked, "")
	hear(message.Answered, "")
	check("보고 있던 탭의 답변이 끝나면", alertDone, "완료")
	press("다")
	check("다음 질문을 적으면", "", "")
	hear(message.Asked, "")
	hear(message.Stopped, "")
	check("중단하면", "", "")
	hear(message.Failed, "")
	check("오류가 나면", alertWaiting, "오류")
	press("다")
	check("오류를 보고 입력하면", "", "")
	hear(message.Asked, "")
	hear(message.Closed, "")
	check("Claude가 꺼지면", "", "")
}

// 사용자가 지은 이름과 색은 앱과 탭 줄에 보이고, 서버가 꺼졌다 켜져도 남아야 한다. 윈도우에서도 돈다.
func TestTabDress(t *testing.T) {
	dir := t.TempDir()
	a := startOne(t, dir, "/bin/sh", 80)
	a.mu.Lock()
	a.desktop = true
	a.startFeeds()
	key := a.active.panes[0].Key
	a.mu.Unlock()
	d := desk{app: a}
	dress := func(title, color string) message.Tab {
		d.do(message.Action{Do: "dress", Pane: key, Text: title, Color: color})
		a.mu.Lock()
		defer a.mu.Unlock()
		return a.state().Tabs[0]
	}
	auto := dress("", "").Name
	if auto == "" {
		t.Fatal("저절로 정한 이름이 있어야 한다")
	}
	if tab := dress(strings.Repeat("가", 50), "pink"); tab.Title != strings.Repeat("가", maxTitle) || tab.Color != "" {
		t.Errorf("긴 이름은 자르고 모르는 색은 쓰지 않아야 하는데 %+v", tab)
	}
	if tab := dress("  서버 \x1b[31m\n배포 ", "red"); tab.Title != "서버 [31m배포" || tab.Color != "red" || tab.Name != auto {
		t.Errorf("보이지 않는 글자를 빼야 하는데 %+v", tab)
	}
	d.do(message.Action{Do: "dress", Pane: "없는 칸", Text: "x"})
	if line := ansi.Strip(a.tabLine()); !strings.Contains(line, "서버 [31m배포") {
		t.Errorf("탭 줄이 %q", line)
	}

	a.saveLayout()
	saved, ok := readLayout(dir)
	if !ok || saved.Tabs[0].Title != "서버 [31m배포" || saved.Tabs[0].Color != "red" {
		t.Fatalf("적어 둔 배치가 %+v", saved)
	}
	other := t.TempDir()
	text, err := os.ReadFile(layoutPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(layoutPath(other), text, 0o600); err != nil {
		t.Fatal(err)
	}
	b := startOne(t, other, "/bin/sh", 80)
	if b.tabs[0].title != "서버 [31m배포" || b.tabs[0].color != "red" {
		t.Errorf("되살린 탭이 %q %q", b.tabs[0].title, b.tabs[0].color)
	}
	if tab := dress("", ""); tab.Title != "" || tab.Color != "" {
		t.Errorf("비우면 원래대로 돌아가야 하는데 %+v", tab)
	}
}

// 새 탭의 색은 저절로 정해지고, 다른 탭과 되도록 겹치지 않아야 한다.
func TestNewColor(t *testing.T) {
	firsts := map[string]bool{}
	for range 200 {
		var tabs []*tab
		used := map[string]int{}
		for i := range maxTabs {
			color := newColor(tabs)
			if !slices.Contains(tabColors, color) || used[color] > i/len(tabColors) {
				t.Fatalf("%d번째 탭의 색이 %q인데 지금까지 %v", i+1, color, used)
			}
			used[color]++
			tabs = append(tabs, &tab{color: color})
			firsts[tabs[0].color] = true
		}
	}
	if len(firsts) != len(tabColors) {
		t.Errorf("첫 탭의 색도 무작위여야 하는데 %v만 나왔다", firsts)
	}
	if color := newColor([]*tab{{}, {}, {color: "red"}}); color == "red" {
		t.Error("색이 없는 탭은 세지 않고, 쓰고 있는 색은 피해야 한다")
	}
}
