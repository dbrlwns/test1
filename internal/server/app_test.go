package server

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"charm.land/cvt"
	"github.com/charmbracelet/x/ansi"

	"ttyl/internal/claude"
	"ttyl/internal/history"
	"ttyl/internal/message"
)

// 서버는 자기 실행 파일의 사본을 Claude의 훅으로 쓴다. 테스트에서는 이 테스트 파일이 그 사본이 된다.
func TestMain(m *testing.M) {
	if len(os.Args) == 3 && os.Args[1] == "hook" {
		claude.Hook(os.Args[2], os.Stdin)
		return
	}
	os.Exit(m.Run())
}

// startApp은 칸이 좌우로 두 개인 탭 하나로 시작하고, 왼쪽 칸을 고른다. 빨리 뜨는 /bin/sh를 쓰고, 기록은 임시 폴더에 둔다.
func startApp(t *testing.T, cols int) *app {
	t.Helper()
	return startShell(t, "/bin/sh", cols)
}

func startShell(t *testing.T, shell string, cols int) *app {
	t.Helper()
	return startIn(t, t.TempDir(), shell, cols)
}

func startIn(t *testing.T, dir, shell string, cols int) *app {
	t.Helper()
	a := startOne(t, dir, shell, cols)
	a.addPane()
	a.moveFocus(-1)
	return a
}

// startOne은 처음 켰을 때처럼 칸 하나로 시작한다.
func startOne(t *testing.T, dir, shell string, cols int) *app {
	t.Helper()
	t.Setenv("SHELL", shell)
	a, err := newApp(dir, cols, 24)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { // 임시 폴더를 지우기 전에, 거기에 기록하는 칸을 모두 닫는다.
		a.mu.Lock()
		for _, tab := range a.tabs {
			for _, p := range tab.panes {
				p.Hangup()
			}
		}
		a.mu.Unlock()
		<-a.done
		if a.history != nil {
			a.history.Close()
		}
	})
	return a
}

// startZsh는 기록이 되는 zsh로 시작한다. 사용자의 zsh 설정은 읽지 않는다.
func startZsh(t *testing.T) *app {
	t.Helper()
	return startZshIn(t, t.TempDir())
}

func startZshIn(t *testing.T, dir string) *app {
	t.Helper()
	if _, err := os.Stat("/bin/zsh"); err != nil {
		t.Skip("zsh가 없다")
	}
	home := t.TempDir()
	// 맥의 기본 프롬프트에는 컴퓨터 이름이 들어간다. 이름이 길면 적어 둔 명령이 두 줄로 나뉘어 찾지 못한다.
	if err := os.WriteFile(filepath.Join(home, ".zshrc"), []byte("PROMPT='%1~ %# '\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("ZDOTDIR", home)
	return startIn(t, dir, "/bin/zsh", 80)
}

func paneCount(a *app) int {
	count, _ := selected(a)
	return count
}

// selected는 보고 있는 탭의 칸 수와 선택된 칸이다.
func selected(a *app) (count, focus int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.active == nil {
		return 0, 0
	}
	return len(a.active.panes), a.active.focus
}

func tabCount(a *app) int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.tabs)
}

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for range 500 {
		if ok() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal(what)
}

// expect는 칸의 수와 선택된 칸이 기대한 값이 될 때까지 기다린다. 셸이 끝나는 데는 시간이 조금 걸린다.
func expect(t *testing.T, a *app, count, focus int) {
	t.Helper()
	var gotCount, gotFocus int
	for range 500 {
		gotCount, gotFocus = selected(a)
		if gotCount == count && gotFocus == focus {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("칸 %d개에 선택된 칸 %d, 기대한 값은 %d개에 %d", gotCount, gotFocus, count, focus)
}

func TestAddPane(t *testing.T) {
	a := startOne(t, t.TempDir(), "/bin/sh", 81)
	expect(t, a, 1, 0)
	expectWidths(t, a, "처음에는 칸 하나", 81)
	first := a.active.panes[0]
	a.addPane()
	expect(t, a, 2, 1)
	expectWidths(t, a, "나눈 뒤", 40, 40)
	a.addPane()
	expect(t, a, 2, 1)
	if !strings.Contains(a.notice, "2개까지") {
		t.Errorf("칸을 더 만들 수 없는 이유를 알려 줘야 하는데 %q", a.notice)
	}

	a.send([]byte("exit\r"))
	expect(t, a, 1, 0) // 새 칸을 닫으면 원래 있던 칸으로 돌아온다
	if a.active.panes[0] != first {
		t.Error("선택된 칸이 아니라 다른 칸이 닫혔다")
	}
	expectWidths(t, a, "닫은 뒤", 81)
}

func TestAddPaneNeedsRoom(t *testing.T) {
	enough := 2*minPaneWidth + 1 // 칸 두 개와 구분선
	a := startOne(t, t.TempDir(), "/bin/sh", enough-1)
	a.addPane()
	expect(t, a, 1, 0)
	if a.notice == "" {
		t.Error("왜 만들지 못했는지 알려 줘야 한다")
	}
	keys := keyboard{app: a}
	keys.press([]byte("x"))
	if a.notice != "" {
		t.Error("다음 키를 누르면 알림이 사라져야 한다")
	}
	a.resize(enough, 24)
	a.addPane()
	expect(t, a, 2, 1)
}

func TestClosePane(t *testing.T) {
	for _, key := range []string{"w", "W", "ㅈ", "ㅉ", "\x17"} {
		a := startApp(t, 80)
		right := a.active.panes[1]
		keys := keyboard{app: a}
		keys.press([]byte(commandKey + key))
		expect(t, a, 1, 0)
		if a.active.panes[0] != right {
			t.Errorf("%q를 눌렀을 때 선택된 칸이 아니라 다른 칸이 닫혔다", key)
		}
	}
}

// 터미널이 닫혔다는 신호를 무시하는 셸도 닫혀야 한다.
func TestCloseStubbornShell(t *testing.T) {
	a := startApp(t, 80)
	a.send([]byte("trap '' HUP; echo $((6*7))ok\r"))
	waitFor(t, "셸이 신호를 무시할 준비를 마쳐야 한다", func() bool {
		a.mu.Lock()
		defer a.mu.Unlock()
		return strings.Contains(a.active.panes[0].Screen.Render(), "42ok")
	})
	a.closePane(nil)
	expect(t, a, 1, 0)
}

// 명령이 실행 중인 칸은 먼저 물어보고, 한 번 더 눌렀을 때만 닫아야 한다. 실행 중인지는 zsh일 때만 안다.
func TestCloseRunningPane(t *testing.T) {
	a := startZsh(t)
	a.send([]byte("sleep 100\r"))
	running := func() bool {
		a.mu.Lock()
		defer a.mu.Unlock()
		return a.active.panes[0].Running()
	}
	waitFor(t, "명령이 실행 중이어야 한다", running)

	keys := keyboard{app: a}
	closeKeys := []byte(commandKey + "w")
	asks := func(when string) {
		t.Helper()
		keys.press(closeKeys)
		if keys.asked != a.active.panes[0] || a.notice == "" {
			t.Fatalf("%s: 실행 중인 명령이 있으면 닫기 전에 물어봐야 한다", when)
		}
	}
	asks("처음 눌렀을 때")
	keys.press([]byte("x"))
	asks("다른 글자를 입력한 뒤")
	keys.press([]byte(commandKey + "\x1b[D"))
	asks("다른 단축키를 누른 뒤")
	keys.press(closeKeys)
	expect(t, a, 1, 0)
}

// 마지막 칸이 닫히면 서버가 끝난다. 그 순간에 새 칸을 만들려고 해도 탈이 없어야 한다.
func TestAddPaneAfterLastOneCloses(t *testing.T) {
	a := startApp(t, 80)
	a.send([]byte("exit\r"))
	expect(t, a, 1, 0)
	a.send([]byte("exit\r"))
	expect(t, a, 0, 0)

	a.addPane()
	a.addTab()
	expect(t, a, 0, 0)
}

// 칸이 닫히는 동안 창 크기가 바뀌어도, 이미 닫힌 칸을 만지면 안 된다. go test -race로 돌려야 잡을 수 있다.
//
// macOS의 /bin/sh(bash 3.2)는 크기가 쉴 새 없이 바뀌면 가끔 강제로 종료돼서, 닫지 않은 칸까지 닫힌다. 그래서 zsh로 한다.
func TestResizeWhileClosing(t *testing.T) {
	a := startZsh(t)
	for i := range 10 {
		if i%2 == 0 {
			a.addTab()
		} else { // 두 칸짜리 탭에서 하나를 닫는 경우
			a.addTab()
			a.addPane()
		}
		tab, before := a.active, paneCount(a)
		a.send([]byte("exit\r"))
		for i := 0; i < 5000 && a.activeCount(tab) == before; i++ {
			a.resize(80+30*(i%2), 24) // 모든 칸의 너비가 매번 바뀐다
		}
		if before == 2 {
			a.send([]byte("exit\r"))
		}
		waitFor(t, "새 탭이 닫혀야 한다", func() bool { return tabCount(a) == 1 })
		expect(t, a, 2, 0)
	}
}

func (a *app) activeCount(t *tab) int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(t.panes)
}

// Ctrl+B를 누르면 다음에 누를 키를 알려 준다. 아무 반응이 없으면 키가 먹었는지 알 수 없다.
func TestCommandGuide(t *testing.T) {
	a := startApp(t, 80)
	keys := keyboard{app: a}

	keys.press([]byte(commandKey))
	if a.notice != commandGuide {
		t.Errorf("Ctrl+B를 누른 뒤의 알림이 %q, 기대한 값 %q", a.notice, commandGuide)
	}
	a.resize(100, 24)
	keys.press(nil) // 창 크기만 바뀌면 키 없이 불린다
	if a.notice != commandGuide {
		t.Error("창 크기가 바뀌어도, 다음 키를 기다리는 동안에는 안내가 보여야 한다")
	}
	keys.press([]byte("\x1b[C"))
	expect(t, a, 2, 1)
	if a.notice != "" {
		t.Errorf("다음 키를 눌렀는데 알림이 남아 있다: %q", a.notice)
	}
}

// 알림은 구분선 자리까지 쓴다. 사라진 뒤에 그 자리에 흔적이 남으면 안 된다.
func TestNoticeLeavesNothing(t *testing.T) {
	a := startApp(t, 80)
	window := cvt.NewEmulator(80, 24)
	bottom := func() string {
		window.Write(a.frame())
		rows := strings.Split(window.Render(), "\n")
		return rows[len(rows)-1]
	}

	before := bottom()
	a.setNotice("알림")
	if !strings.Contains(bottom(), "알림") {
		t.Error("알림이 맨 아랫줄에 보여야 한다")
	}
	a.setNotice("")
	if after := bottom(); after != before {
		t.Errorf("알림이 사라진 뒤의 아랫줄이 %q, 기대한 값 %q", after, before)
	}
}

// 한글 입력 상태에서 누른 키와 Ctrl을 떼지 않고 누른 키도 같은 일을 해야 한다.
func TestCommandKeys(t *testing.T) {
	moved := func(a *app) bool { return a.active.focus == 1 && paneCount(a) == 2 }
	added := func(a *app) bool { return strings.Contains(a.notice, "2개까지") } // 이미 둘이라 거절한다
	opened := func(a *app) bool { return tabCount(a) == 2 }
	unplugged := func(a *app) bool { return !a.mouse }
	turned := func(a *app) bool { return a.active.stacked }
	left := func(a *app) bool { return len(a.leave) == 1 }
	secret := func(a *app) bool { return strings.Contains(a.notice, "원래 기록하지 않아요") } // sh에서는 켤 것이 없다
	for key, worked := range map[string]func(*app) bool{
		"\x1b[C": moved, "\x1bOC": moved, "\x1b[1;5C": moved, "\x1b[B": moved,
		"t": opened, "T": opened, "ㅅ": opened, "ㅆ": opened, "\x14": opened,
		"s": turned, "S": turned, "ㄴ": turned, "\x13": turned,
		"9": func(a *app) bool { return strings.Contains(a.notice, "9번 탭은 없어요") },
		"n": added, "N": added, "ㅜ": added, "\x0e": added,
		"/": (*app).covered, "\x1f": (*app).covered,
		"p": secret, "P": secret, "ㅔ": secret, "ㅖ": secret, "\x10": secret,
		"u": (*app).scrolling, "U": (*app).scrolling, "ㅕ": (*app).scrolling, "\x15": (*app).scrolling, "[": (*app).scrolling,
		"?": (*app).covered,
		"m": unplugged, "M": unplugged, "ㅡ": unplugged,
		"d": left, "D": left, "ㅇ": left, "\x04": left,
	} {
		a := startApp(t, 80)
		keys := keyboard{app: a}
		keys.press([]byte(commandKey))
		keys.press([]byte(key))
		if !worked(a) {
			t.Errorf("Ctrl+B 다음에 %q를 눌렀는데 해야 할 일을 하지 않았다", key)
		}
	}
}

func TestSplitNarrowWindow(t *testing.T) {
	for length := range 4 {
		if first, second := split(length, 0.9); first != 1 || second != 1 {
			t.Errorf("길이 %d를 %d와 %d로 나눴다. 아무리 짧아도 한 글자씩은 있어야 한다", length, first, second)
		}
	}
}

func paneWidths(a *app) []int {
	a.mu.Lock()
	defer a.mu.Unlock()
	var widths []int
	for _, p := range a.active.panes {
		widths = append(widths, p.Screen.Width())
	}
	return widths
}

func expectWidths(t *testing.T, a *app, when string, want ...int) {
	t.Helper()
	if got := paneWidths(a); !slices.Equal(got, want) {
		t.Errorf("%s: 칸 너비가 %v, 기대한 값 %v", when, got, want)
	}
}

func TestResizePane(t *testing.T) {
	const left, right = "\x1b[D", "\x1b[C"
	a := startApp(t, 81) // 40 + 구분선 + 40
	keys := keyboard{app: a}

	keys.press([]byte(commandKey + "r"))
	if a.notice != resizeGuide {
		t.Errorf("크기 조절 안내가 보여야 하는데 %q", a.notice)
	}
	keys.press([]byte(right))
	keys.press([]byte(right)) // Ctrl+B를 다시 누르지 않아도 이어서 조절된다
	expectWidths(t, a, "→ 두 번", 44, 36)
	keys.press([]byte(left))
	expectWidths(t, a, "← 한 번", 42, 38)

	a.resize(161, 24)
	a.resize(81, 24)
	expectWidths(t, a, "창을 넓혔다가 되돌린 뒤", 42, 38)

	keys.press([]byte("="))
	expectWidths(t, a, "=", 40, 40)
	keys.press([]byte("\r"))
	if keys.resizing || a.notice != "" {
		t.Error("Enter를 누르면 크기 조절이 끝나고 안내가 사라져야 한다")
	}

	// 맨 오른쪽 칸도 →가 넓히는 키다. 이때는 왼쪽 칸이 내준다.
	keys.press([]byte(commandKey + right + commandKey + "r" + right))
	expectWidths(t, a, "맨 오른쪽 칸에서 →", 38, 42)
}

func TestResizeLimits(t *testing.T) {
	a := startZsh(t) // 크기를 몰아서 바꾸므로 /bin/sh는 쓸 수 없다. TestResizeWhileClosing의 설명을 보라.
	a.resize(81, 24)
	keys := keyboard{app: a}
	keys.press([]byte(commandKey + "r" + strings.Repeat("\x1b[C", 50)))
	expectWidths(t, a, "끝까지 넓힘", 80-minPaneWidth, minPaneWidth)
	if a.notice == "" || a.notice == resizeGuide {
		t.Errorf("더 넓힐 수 없다고 알려 줘야 하는데 %q", a.notice)
	}
	keys.press([]byte(strings.Repeat("\x1b[D", 50)))
	expectWidths(t, a, "끝까지 좁힘", minPaneWidth, 80-minPaneWidth)
}

// 끝내는 것을 잊고 바로 명령을 입력해도 첫 글자가 사라지면 안 된다.
func TestTypingEndsResize(t *testing.T) {
	a := startApp(t, 81)
	keys := keyboard{app: a}
	keys.press([]byte(commandKey + "r\x1b[C" + "echo $((6*7))ok\r"))
	if keys.resizing {
		t.Error("다른 키를 누르면 크기 조절이 끝나야 한다")
	}
	waitFor(t, "입력한 명령이 그대로 실행돼야 한다", func() bool {
		a.mu.Lock()
		defer a.mu.Unlock()
		return strings.Contains(a.active.panes[0].Screen.Render(), "42ok")
	})
}

func TestResizeOnlyPane(t *testing.T) {
	a := startApp(t, 80)
	a.send([]byte("exit\r"))
	expect(t, a, 1, 0)
	keys := keyboard{app: a}
	keys.press([]byte(commandKey + "r\x1b[C"))
	expectWidths(t, a, "칸 하나", 80)
}

// recorded는 text라는 명령의 기록을 찾는다. 아직 없으면 ID가 0이다.
func recorded(t *testing.T, a *app, text string) history.Command {
	t.Helper()
	found, err := a.history.Find(history.Query{Word: text})
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range found {
		if e.Command != nil && e.Command.Text == text {
			return *e.Command
		}
	}
	return history.Command{}
}

// 칸마다 세션이 다르고, 한 칸에서 실행한 명령은 세션이 같아야 한다.
func TestSessions(t *testing.T) {
	a := startZsh(t)
	keys := keyboard{app: a}
	keys.press([]byte("echo first\recho second\r" + commandKey + "\x1b[C" + "echo third\r"))
	waitFor(t, "세 명령이 모두 저장돼야 한다", func() bool {
		return recorded(t, a, "echo second").Exited && recorded(t, a, "echo third").Exited
	})
	first, second, third := recorded(t, a, "echo first"), recorded(t, a, "echo second"), recorded(t, a, "echo third")
	if first.SessionID == 0 || first.SessionID != second.SessionID {
		t.Errorf("같은 칸의 명령인데 세션이 %d와 %d", first.SessionID, second.SessionID)
	}
	if third.SessionID == 0 || third.SessionID == first.SessionID {
		t.Errorf("다른 칸의 명령인데 세션이 %d와 %d", first.SessionID, third.SessionID)
	}
}

// 명령은 시작하자마자 저장되고, 끝나기 전에 칸이 닫혀도 그때까지의 출력이 남아야 한다.
func TestRecordInterrupted(t *testing.T) {
	a := startZsh(t)
	const text = "echo before; sleep 100"
	a.send([]byte(text + "\r"))
	waitFor(t, "시작한 명령이 실행 중으로 저장돼야 한다", func() bool {
		c := recorded(t, a, text)
		return c.ID != 0 && c.Running()
	})
	waitFor(t, "출력이 화면에 나와야 한다", func() bool {
		a.mu.Lock()
		defer a.mu.Unlock()
		return strings.Contains(a.active.panes[0].Screen.Render(), "\nbefore")
	})
	keys := keyboard{app: a}
	keys.press([]byte(commandKey + "w" + commandKey + "w"))
	expect(t, a, 1, 0)

	c := recorded(t, a, text)
	if c.Running() || c.Exited {
		t.Errorf("중단된 명령의 결과가 %q", result(history.Entry{Command: &c}))
	}
	if output, err := a.history.Output(c.ID); err != nil || output != "before" {
		t.Errorf("출력이 %q(오류 %v), 기대한 값 \"before\"", output, err)
	}
}

// 칸에서 claude를 켜면 질문과 답변이 그 칸의 세션으로 저장돼야 한다. 진짜 Claude 대신,
// 받은 설정 파일 옆의 훅을 부르고 받은 인자를 적어 두는 가짜를 쓴다.
func TestClaude(t *testing.T) {
	dir, err := os.MkdirTemp("/tmp", "ttyl test") // t.TempDir은 소켓 경로로 쓰기에 너무 길다
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	bin := t.TempDir()
	calls := filepath.Join(bin, "calls")
	fake := `#!/bin/sh
echo "$*" >> "` + calls + `"
[ "$1" = --settings ] && [ "$2" != mine ] || exit 0
dir=$(dirname "$2")
send() { printf '{"hook_event_name":"%s","session_id":"talk","prompt_id":"%s","cwd":"/work","prompt":"질문 %s","last_assistant_message":"배포 %s"}' "$1" "$3" "$3" "$3" | "$dir/ttyl-hook" hook "$dir"; }
send UserPromptSubmit $3 $3
[ "$4" = wait ] && read line
[ "$4" = stop ] || send Stop $3 $3
`
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(fake), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	a := startZshIn(t, dir)
	listener, err := net.Listen("unix", message.SocketPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go listen(message.NewLink(conn), a, nil, nil)
		}
	}()

	a.send([]byte("claude one\rclaude two stop\r claude hidden\rclaude --settings mine\recho finished\r"))
	waitFor(t, "명령이 모두 끝나야 한다", func() bool { return recorded(t, a, "echo finished").Exited })

	found, err := a.history.Find(history.Query{Word: ""})
	if err != nil {
		t.Fatal(err)
	}
	turns := map[string]*history.Turn{}
	for _, e := range found {
		if e.Turn != nil {
			turns[e.Turn.Question] = e.Turn
		}
	}
	one, two := turns["질문 one"], turns["질문 two"]
	if len(turns) != 2 || one == nil || two == nil {
		t.Fatalf("저장된 질문이 %v, 기대한 값은 one과 two", turns)
	}
	if want := recorded(t, a, "claude one").SessionID; want == 0 || one.SessionID != want {
		t.Errorf("대화의 세션이 %d, 기대한 값은 claude를 켠 칸의 %d", one.SessionID, want)
	}
	if answer, err := a.history.AnswerOf(one.ID); err != nil || answer != "배포 one" || one.AnsweredAt.IsZero() {
		t.Errorf("답변이 %q(오류 %v), 기대한 값 \"배포 one\"", answer, err)
	}
	if !two.AnsweredAt.IsZero() {
		t.Error("도중에 멈춘 질문은 답변이 없어야 한다")
	}
	if found, err := a.history.Find(history.Query{Word: "배포"}); err != nil || len(found) != 1 || found[0].Turn == nil {
		t.Errorf("답변에 든 두 글자 낱말로 대화 하나를 찾아야 하는데 %d개(오류 %v)", len(found), err)
	}

	// 시크릿 모드에서 묻거나 답한 것은 저장하지 않는다. 물은 뒤에 모드를 꺼도 그 답변은 저장하지 않는다.
	keys := keyboard{app: a}
	secret := commandKey + "p"
	keys.press([]byte(secret))
	a.send([]byte("claude three wait\r"))
	waitFor(t, "세 번째 claude가 켜져야 한다", func() bool {
		text, _ := os.ReadFile(calls)
		return strings.Contains(string(text), "three")
	})
	time.Sleep(300 * time.Millisecond) // 질문이 서버에 닿을 때까지
	keys.press([]byte(secret))
	a.send([]byte("\recho again\r"))
	waitFor(t, "시크릿 모드를 끄면 다시 저장돼야 한다", func() bool { return recorded(t, a, "echo again").Exited })
	if found, err := a.history.Find(history.Query{Word: "three"}); err != nil || len(found) != 0 {
		t.Errorf("시크릿 모드에서 한 일이 %d개 저장됐다(오류 %v)", len(found), err)
	}

	// 기록하지 않는 두 경우에는 사용자가 넘긴 인자만 그대로 가야 한다.
	text, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(text)), "\n")
	if want := []string{"hidden", "--settings mine"}; len(lines) != 5 || !slices.Equal(lines[2:4], want) {
		t.Errorf("claude가 받은 인자가 %q, 가운데 둘의 기대한 값 %q", lines, want)
	}
}

// 기록을 시작한다는 말은 처음 접속한 창에 한 번만 보여야 한다.
func TestGreetOnce(t *testing.T) {
	a := startApp(t, 80)
	a.resize(80, 24)
	a.greet()
	if a.notice != greeting {
		t.Errorf("처음 접속했을 때의 알림이 %q, 기대한 값 %q", a.notice, greeting)
	}
	a.setNotice("")
	a.greet()
	if a.notice != "" {
		t.Errorf("두 번째에도 알림이 나왔다: %q", a.notice)
	}
}

// 시크릿 모드에서 실행한 명령은 저장하지 않는다. 켜기 전에 시작한 명령은 켜기 전까지의 출력만 저장한다.
func TestSecretCommands(t *testing.T) {
	a := startZsh(t)
	keys := keyboard{app: a}
	shows := func(text string) func() bool {
		return func() bool {
			a.mu.Lock()
			defer a.mu.Unlock()
			return strings.Contains(a.active.panes[0].Screen.Render(), "\n"+text)
		}
	}
	a.send([]byte("echo before; read; echo after\r"))
	waitFor(t, "첫 출력이 나와야 한다", shows("before"))
	keys.press([]byte(commandKey + "p"))
	if a.notice != secretGuide {
		t.Errorf("시크릿 모드를 켰을 때의 알림이 %q", a.notice)
	}
	keys.press([]byte("\r"))
	label := func(i int) string {
		a.mu.Lock()
		defer a.mu.Unlock()
		return a.label(i)
	}
	if label := label(0); !strings.Contains(label, "시크릿") {
		t.Errorf("시크릿 모드인 칸의 안내가 %q", label)
	}
	if label := label(1); strings.Contains(label, "시크릿") {
		t.Errorf("옆 칸은 시크릿 모드가 아닌데 안내가 %q", label)
	}
	waitFor(t, "켜기 전에 시작한 명령도 끝은 저장돼야 한다", func() bool {
		return recorded(t, a, "echo before; read; echo after").Exited
	})
	output, err := a.history.Output(recorded(t, a, "echo before; read; echo after").ID)
	if err != nil || output != "before" {
		t.Errorf("저장된 출력이 %q(오류 %v), 기대한 값 \"before\"", output, err)
	}

	a.send([]byte("echo hidden; read\r"))
	waitFor(t, "숨길 명령이 실행돼야 한다", shows("hidden"))
	keys.press([]byte(commandKey + "p" + "\r")) // 명령이 끝나기 전에 끈다
	a.send([]byte("echo shown\r"))
	waitFor(t, "끈 뒤의 명령은 저장돼야 한다", func() bool { return recorded(t, a, "echo shown").Exited })
	if found, err := a.history.Find(history.Query{Word: "hidden"}); err != nil || len(found) != 0 {
		t.Errorf("시크릿 모드에서 실행한 명령이 %d개 저장됐다(오류 %v)", len(found), err)
	}
}

func TestDeleteInSearch(t *testing.T) {
	a := startApp(t, 80)
	at := time.Unix(100, 0)
	for _, c := range []*history.Command{
		{SessionID: 77, Text: "one", StartedAt: at, Exited: true},
		{SessionID: 77, Text: "two", StartedAt: at, Exited: true},
		{SessionID: 77, Text: "three", StartedAt: at, Exited: true},
		{SessionID: 88, Text: "other", StartedAt: at, Exited: true},
	} {
		if err := a.history.Save(c); err != nil {
			t.Fatal(err)
		}
	}
	keys := keyboard{app: a}
	press := func(key, when string, want ...string) {
		t.Helper()
		keys.press([]byte(key))
		var got []string
		for _, e := range a.search.found {
			got = append(got, e.Command.Text)
		}
		if !slices.Equal(got, want) {
			t.Fatalf("%s: 남은 기록이 %q, 기대한 값 %q", when, got, want)
		}
	}
	const down, del = "\x1b[B", "\x04"
	press(commandKey+"/", "열었을 때", "other", "three", "two", "one")
	press(down+del, "묻기만 했을 때", "other", "three", "two", "one")
	lines, _ := a.search.draw(80, 24)
	if help := lines[len(lines)-1]; !strings.Contains(help, "A 이 칸 전체 3개 · Esc 취소") {
		t.Errorf("무엇을 지울지 다 보여야 하는데 %q", help)
	}
	press("\x1b", "Esc로 취소했을 때", "other", "three", "two", "one")
	press(del+"x", "다른 키를 눌렀을 때", "other", "three", "two", "one")
	press(del+"\r", "하나만 지웠을 때", "other", "two", "one")
	press("\r"+del+"a", "읽다가 세션을 지웠을 때", "other")
	press(del+"a", "세션에 기록이 하나뿐일 때 A", "other")
	press(del+"\r", "마지막 기록을 지웠을 때")
	press(del+"\r", "지울 것이 없을 때")
}

// 안내가 너비 80글자인 창에서 잘리면 안 된다. 맨 앞에 빈칸이 하나 붙는다.
func TestGuidesFit(t *testing.T) {
	for _, guide := range []string{commandGuide, resizeGuide, scrollGuide, selectGuide, rollGuide, dragGuide, fullScreenGuide, secretGuide, greeting, unavailableGreeting,
		restoredGreeting, resumeGreeting, zoomedNotice, fullNotice} {
		if width := ansi.StringWidth(guide) + 1; width > 80 {
			t.Errorf("너비 %d: %s", width, guide)
		}
	}
}

// startSearch는 세션 둘에 기록을 넣고 검색 화면을 연다. 옛 기록 하나는 세션이 없다.
func startSearch(t *testing.T) (a *app, ids []int64) {
	t.Helper()
	a = startApp(t, 80)
	at := func(minute int64) time.Time { return time.Unix(minute*60, 0) }
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	for i, directory := range []string{"/work/ttyl", "/work/shop"} {
		s := &history.Session{Directory: directory, StartedAt: at(int64(10 * i)), EndedAt: at(100)}
		check(a.history.SaveSession(s))
		ids = append(ids, s.ID)
	}
	check(a.history.Save(&history.Command{Text: "old", StartedAt: at(0), Exited: true}))
	check(a.history.Save(&history.Command{SessionID: ids[0], Text: "first", StartedAt: at(1), Exited: true}))
	check(a.history.Save(&history.Command{SessionID: ids[1], Text: "shop", StartedAt: at(11), Exited: true}))
	check(a.history.Ask(&history.Turn{SessionID: ids[0], Prompt: "1", Question: "needle", AskedAt: at(20)}))
	check(a.history.Save(&history.Command{SessionID: ids[0], Text: "last", StartedAt: at(30), Exited: true}))
	a.mu.Lock()
	a.search = newSearch(a.history, a.unavailable, a.problem)
	a.mu.Unlock()
	return a, ids
}

func TestSearchViews(t *testing.T) {
	a, ids := startSearch(t)
	press := func(keys string) {
		for _, key := range strings.Split(keys, " ") {
			if a.search.key(key) {
				t.Fatalf("%q에서 검색 화면이 닫혔다", key)
			}
		}
	}
	// 목록을 한 줄로 이어서 보여 주고, 고른 줄은 []로 감싼다.
	list := func(when, want string) {
		t.Helper()
		var got []string
		for _, s := range a.search.sessions {
			got = append(got, filepath.Base(s.Directory))
		}
		for _, e := range a.search.found {
			got = append(got, strings.Fields(summary(e))[1])
		}
		if len(got) > 0 {
			got[a.search.chosen] = "[" + got[a.search.chosen] + "]"
		}
		if strings.Join(got, " ") != want {
			t.Fatalf("%s: 목록이 %q, 기대한 값 %q", when, got, want)
		}
	}
	const down, enter, save, esc = "\x1b[B", "\r", "\x13", "\x1b"

	list("열었을 때", "[last] needle shop first old")
	press("\t")
	list("명령만", "[last] shop first old")
	press("\t")
	list("대화만", "[needle]")
	press("\t")
	list("세션별", "[shop] ttyl")
	press(down + " " + enter)
	list("세션에 들어갔을 때", "[first] needle last")
	press("\t \t")
	list("세션 안에서 대화만", "[needle]")
	press("\t")
	list("세션 안에서는 세션 목록을 건너뛴다", "[first] needle last")
	press(esc)
	list("세션에서 나왔을 때", "shop [ttyl]")
	press("\t n e e")
	list("찾는 말을 입력했을 때", "[needle]")
	press(save)
	list("찾은 기록의 앞뒤", "first [needle] last")
	press("\x04 " + enter)
	list("세션 안에서 지웠을 때", "first [last]")
	press(esc)
	list("지운 뒤에 나왔을 때", "")
	press("\x7f \x7f \x7f")
	list("찾는 말을 지웠을 때", "[last] shop first old")
	press("\x1b[6~ " + save)
	if a.search.session != 0 || a.search.message == "" {
		t.Error("세션이 없는 옛 기록이면, 들어가지 않고 이유를 알려 줘야 한다")
	}
	press("\t \t \t \x04 x")
	list("세션을 지우지 않았을 때", "[shop] ttyl")
	press("\x04 " + enter)
	list("세션을 지웠을 때", "[ttyl]")
	if size, err := a.history.SessionSize(ids[1]); err != nil || size != 0 {
		t.Errorf("지운 세션에 기록이 %d개 남았다(오류 %v)", size, err)
	}
	if !a.search.key(esc) {
		t.Error("목록에서 Esc를 누르면 닫혀야 한다")
	}
}

// 맨 아랫줄의 안내는 너비 80글자인 창에서 어느 화면이든 잘리지 않아야 한다.
func TestSearchHelpFits(t *testing.T) {
	a, _ := startSearch(t)
	check := func(when string) {
		t.Helper()
		lines, _ := a.search.draw(80, 24)
		if help := ansi.Strip(lines[len(lines)-1]); strings.Contains(help, "…") {
			t.Errorf("%s: 안내가 잘렸다: %q", when, help)
		}
		for i, line := range lines {
			if width := ansi.StringWidth(line); width != 80 {
				t.Errorf("%s: %d번째 줄의 너비가 %d", when, i, width)
			}
		}
	}
	for range viewCount {
		check(a.search.view.String())
		a.search.key("\x04")
		check(a.search.view.String() + " 지우기")
		a.search.key("\x1b")
		a.search.key("\t")
	}
	if lines, _ := a.search.draw(80, 24); !strings.Contains(lines[0], "기록 파일 ") {
		t.Errorf("기록 파일의 크기가 보여야 하는데 %q", lines[0])
	}
	a.search.key("\r")
	check("읽기")
	a.search.key("\x13")
	check("세션 안")
	a.search.key("\r")
	check("세션 안에서 읽기")
	a.search.key("\x1b")
	a.search.key("\x1b")
	a.search.key("\x1b[6~")
	a.search.key("\x13")
	check("세션이 없는 옛 기록")
}

func TestSize(t *testing.T) {
	for bytes, want := range map[int64]string{0: "0KB", 1: "1KB", 999_999: "1000KB", 1_250_000: "1.2MB", 3_400_000_000: "3.4GB"} {
		if got := size(bytes); got != want {
			t.Errorf("size(%d) = %q, 기대한 값 %q", bytes, got, want)
		}
	}
}

// 기록 파일을 열 수 없어도 셸은 쓸 수 있어야 하고, 이유를 알려 줘야 하고, 그 파일을 건드리지 않아야 한다.
func TestStartWithoutHistory(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.db")
	broken := strings.Repeat("망가진 기록 파일 ", 1000)
	if err := os.WriteFile(path, []byte(broken), 0o600); err != nil {
		t.Fatal(err)
	}
	a := startZshIn(t, dir)
	a.greet()
	if a.notice != unavailableGreeting {
		t.Errorf("기록하지 않는다고 알려야 하는데 %q", a.notice)
	}

	// 기록하지 않아도, 명령이 실행 중인 칸은 닫기 전에 물어봐야 한다.
	a.send([]byte("echo $((6*7))ok; sleep 100\r"))
	waitFor(t, "셸이 평소처럼 돌아야 한다", func() bool {
		a.mu.Lock()
		defer a.mu.Unlock()
		return strings.Contains(a.active.panes[0].Screen.Render(), "42ok") && a.active.panes[0].Running()
	})
	keys := keyboard{app: a}
	keys.press([]byte(commandKey + "w"))
	if keys.asked == nil {
		t.Error("실행 중인 명령이 있으면 닫기 전에 물어봐야 한다")
	}
	a.hearClaude(&message.Claude{Text: "질문"}) // 탈이 없어야 한다

	keys.press([]byte(commandKey + "/"))
	for _, key := range []string{"", "\t", "\t", "\t", "x", "\r", "\x04", "\x13", "\x1b[B"} {
		keys.press([]byte(key))
		lines, _ := a.search.draw(80, 24)
		if text := ansi.Strip(strings.Join(lines, "")); !strings.Contains(text, "이유: ") || !strings.Contains(text, "지우거나 고치지 않아요") {
			t.Fatalf("%q를 누른 뒤에 이유가 보이지 않는다: %q", key, text)
		}
	}
	keys.press([]byte("\x1b"))
	if a.covered() {
		t.Error("Esc를 누르면 닫혀야 한다")
	}

	keys.press([]byte(commandKey + "w" + commandKey + "w"))
	expect(t, a, 1, 0)
	if after, err := os.ReadFile(path); err != nil || string(after) != broken {
		t.Errorf("망가진 파일의 내용이 달라졌다(오류 %v)", err)
	}
}

// 쓰는 도중에 저장이 안 되면 이유를 볼 수 있어야 하고, 다시 저장되면 그 말이 사라져야 한다.
func TestSaveProblem(t *testing.T) {
	a, _ := startSearch(t)
	// 칸이 켜지면서 세션을 저장하면 문제가 지워진다. 두 칸이 모두 저장한 뒤에 시험해야 한다.
	waitFor(t, "세션 저장", func() bool {
		a.mu.Lock()
		defer a.mu.Unlock()
		for _, p := range a.active.panes {
			if p.Session == 0 {
				return false
			}
		}
		return true
	})
	open := func() (screen string, rows int) {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.search = newSearch(a.history, a.unavailable, a.problem)
		lines, _ := a.search.draw(80, 24)
		// 줄이 바뀐 자리에서 낱말이 갈라지므로 빈칸을 모두 빼고 견준다.
		return strings.ReplaceAll(ansi.Strip(strings.Join(lines, "")), " ", ""), len(lines)
	}
	set := func(err error) string {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.setProblem(err)
		return a.label(a.active.focus)
	}
	if label := set(errors.New("디스크가 가득 찼다")); !strings.Contains(label, "기록 저장 실패") {
		t.Errorf("아랫줄에 저장하지 못한다고 나와야 하는데 %q", label)
	}
	screen, rows := open()
	for _, want := range []string{"디스크가가득찼다", "history.db)", "다른곳으로", "$last"} { // 이유, 위치, 방법, 지난 기록
		if !strings.Contains(screen, want) {
			t.Errorf("검색 화면에 %q가 보여야 한다: %q", want, screen)
		}
	}
	if rows != 24 {
		t.Errorf("화면이 %d줄, 기대한 값 24줄", rows)
	}
	set(nil)
	if screen, _ := open(); strings.Contains(screen, "저장되지않고") {
		t.Error("다시 저장되면 안내가 사라져야 한다")
	}
}

// fakeClipboard는 pbcopy를 흉내 낸다. 테스트가 사용자의 클립보드를 바꾸면 안 된다.
func fakeClipboard(t *testing.T) (copied func() string) {
	t.Helper()
	dir := t.TempDir()
	out := filepath.Join(dir, "copied")
	if err := os.WriteFile(filepath.Join(dir, "pbcopy"), []byte("#!/bin/sh\n/bin/cat > '"+out+"'\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	return func() string {
		text, _ := os.ReadFile(out)
		return string(text)
	}
}

func TestScrollAndCopy(t *testing.T) {
	a := startApp(t, 80)
	copied := fakeClipboard(t)
	left, right := a.active.panes[0], a.active.panes[1]
	a.mu.Lock()
	for i := range 60 {
		left.Update([]byte(fmt.Sprintf("줄 %d\r\n", i)))
	}
	a.mu.Unlock()
	keys := keyboard{app: a}
	scroll := func() bool { return a.scrolling() }
	bottom := func() string {
		a.frame()
		a.mu.Lock()
		defer a.mu.Unlock()
		return ansi.Strip(a.drawn[a.rows-1])
	}

	keys.press([]byte(commandKey + "u"))
	if !scroll() || !strings.Contains(bottom(), scrollGuide) {
		t.Fatalf("올려 보기 안내가 보여야 하는데 %q", bottom())
	}
	if screen := string(a.frame()); strings.Contains(screen, ansi.ShowCursor) {
		t.Error("올려 보는 동안에는 커서가 보이지 않아야 한다")
	}

	// 올려 둔 채로 옆 칸에서 일할 수 있어야 한다.
	keys.press([]byte(commandKey + "\x1b[C"))
	if scroll() || left.Scroll == nil {
		t.Error("옆 칸으로 가도 왼쪽 칸은 올려 둔 채여야 한다")
	}
	keys.press([]byte(commandKey + "\x1b[D"))
	if !scroll() || right.Scroll != nil {
		t.Error("돌아오면 이어서 올려 볼 수 있어야 한다")
	}

	keys.press([]byte("zz")) // 정해 두지 않은 키는 무시한다
	a.mu.Lock()
	first := left.Scroll.Text()
	a.mu.Unlock()
	var number int
	fmt.Sscanf(first, "줄 %d", &number)
	want := fmt.Sprintf("줄 %d\n줄 %d", number, number+1)
	keys.press([]byte(" \x1b[B"))
	if !strings.Contains(bottom(), selectGuide) {
		t.Errorf("고르기 안내가 보여야 하는데 %q", bottom())
	}
	keys.press([]byte("\r"))
	if copied() != want {
		t.Errorf("복사한 글이 %q, 기대한 값 %q", copied(), want)
	}
	if scroll() || !strings.Contains(bottom(), "2줄을 복사했어요") {
		t.Errorf("복사하면 끝나고 알려 줘야 하는데 %q", bottom())
	}

	// 복사하지 못하면 이유를 알리고, 고른 것을 남겨 둔다.
	t.Setenv("PATH", t.TempDir())
	keys.press([]byte(commandKey + "u\r"))
	if !scroll() || !strings.Contains(bottom(), "복사하지 못했어요") {
		t.Errorf("복사하지 못했다고 알려야 하는데 %q", bottom())
	}
	a.resize(60, 24) // 너비가 바뀌면 줄이 다시 나뉜다
	if scroll() {
		t.Error("칸의 너비가 바뀌면 올려 보기가 끝나야 한다")
	}
	keys.press([]byte(commandKey + "u \x1b"))
	if !scroll() {
		t.Error("고르는 중에 누른 첫 Esc는 고르기만 취소해야 한다")
	}
	keys.press([]byte("\x1b"))
	if scroll() {
		t.Error("Esc를 누르면 끝나야 한다")
	}
}

// 화면 전체를 쓰는 프로그램의 칸에서는, 그 프로그램에서 올리는 방법을 알려 준다.
func TestScrollFullScreenProgram(t *testing.T) {
	a := startApp(t, 80)
	a.mu.Lock()
	a.active.panes[0].Update([]byte("\x1b[?1049h"))
	a.mu.Unlock()
	keys := keyboard{app: a}
	keys.press([]byte(commandKey + "u"))
	a.frame()
	if bottom := ansi.Strip(a.drawn[a.rows-1]); !strings.Contains(bottom, fullScreenGuide) {
		t.Errorf("안내가 %q", bottom)
	}
}

func TestHelp(t *testing.T) {
	a := startApp(t, 80)
	keys := keyboard{app: a}
	screen := func(cols, rows int) string {
		t.Helper()
		lines := a.help.draw(cols, rows)
		if len(lines) != rows {
			t.Errorf("높이 %d인 창에 %d줄을 그렸다", rows, len(lines))
		}
		for _, line := range lines {
			if width := ansi.StringWidth(line); width != cols {
				t.Errorf("너비가 %d: %q", width, line)
			}
		}
		return ansi.Strip(strings.Join(lines, "\n"))
	}
	keys.press([]byte(commandKey + "?"))
	if all := screen(80, 24); strings.Contains(all, "…") {
		t.Errorf("흔한 크기(80x24)의 창에서는 잘리지 않아야 한다:\n%s", all)
	} else {
		for _, s := range shortcuts {
			if !strings.Contains(all, s.does) {
				t.Errorf("%q가 보이지 않는다", s.does)
			}
		}
	}
	// 낮은 창에서는 넘겨 볼 수 있어야 한다.
	screen(40, 2)
	keys.press([]byte(strings.Repeat("\x1b[B", 100)))
	if last := shortcuts[len(shortcuts)-1].key; !strings.Contains(screen(80, 10), last) {
		t.Errorf("끝까지 넘겼는데 %q가 보이지 않는다", last)
	}
	keys.press([]byte("x"))
	if a.covered() {
		t.Error("다른 키를 누르면 닫혀야 한다")
	}
}
