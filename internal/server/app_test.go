package server

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"charm.land/cvt"
)

// startApp은 칸 두 개로 시작한다. 빨리 뜨는 /bin/sh를 쓰고, 기록은 임시 폴더에 둔다.
func startApp(t *testing.T, cols int) *app {
	t.Helper()
	return startShell(t, "/bin/sh", cols)
}

func startShell(t *testing.T, shell string, cols int) *app {
	t.Helper()
	t.Setenv("SHELL", shell)
	a, err := newApp(t.TempDir(), cols, 24)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func paneCount(a *app) int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.panes)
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
		a.mu.Lock()
		gotCount, gotFocus = len(a.panes), a.focus
		a.mu.Unlock()
		if gotCount == count && gotFocus == focus {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("칸 %d개에 선택된 칸 %d, 기대한 값은 %d개에 %d", gotCount, gotFocus, count, focus)
}

func TestAddPane(t *testing.T) {
	a := startApp(t, 80)
	left, right := a.panes[0], a.panes[1]

	a.addPane()
	expect(t, a, 3, 1)
	if a.panes[0] != left || a.panes[2] != right {
		t.Error("새 칸은 선택된 칸의 바로 오른쪽에 생겨야 한다")
	}

	a.send([]byte("exit\r"))
	expect(t, a, 2, 0) // 새 칸을 닫으면 원래 있던 칸으로 돌아온다
}

func TestAddPaneNeedsRoom(t *testing.T) {
	enough := 3*minPaneWidth + 2 // 칸 세 개와 구분선 두 개

	t.Run("딱 맞는 너비", func(t *testing.T) {
		a := startApp(t, enough)
		a.addPane()
		expect(t, a, 3, 1)
	})
	t.Run("한 글자 모자란 너비", func(t *testing.T) {
		a := startApp(t, enough-1)
		a.addPane()
		expect(t, a, 2, 0)
		if a.notice == "" {
			t.Error("왜 만들지 못했는지 알려 줘야 한다")
		}
		keys := keyboard{app: a}
		keys.press([]byte("x"))
		if a.notice != "" {
			t.Error("다음 키를 누르면 알림이 사라져야 한다")
		}
	})
}

func TestClosePane(t *testing.T) {
	for _, key := range []string{"w", "W", "ㅈ", "ㅉ", "\x17"} {
		a := startApp(t, 80)
		left, right := a.panes[0], a.panes[1]
		a.addPane() // 가운데에 생기고, 선택된다
		keys := keyboard{app: a}
		keys.press([]byte(commandKey + key))
		expect(t, a, 2, 0)
		if a.panes[0] != left || a.panes[1] != right {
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
		return strings.Contains(a.panes[0].Screen.Render(), "42ok")
	})
	a.closePane(nil)
	expect(t, a, 1, 0)
}

// 명령이 실행 중인 칸은 먼저 물어보고, 한 번 더 눌렀을 때만 닫아야 한다. 실행 중인지는 zsh일 때만 안다.
func TestCloseRunningPane(t *testing.T) {
	if _, err := os.Stat("/bin/zsh"); err != nil {
		t.Skip("zsh가 없다")
	}
	home := t.TempDir() // 사용자의 zsh 설정을 읽지 않게 한다
	if err := os.WriteFile(filepath.Join(home, ".zshrc"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("ZDOTDIR", home)
	a := startShell(t, "/bin/zsh", 80)
	a.send([]byte("sleep 100\r"))
	running := func() bool {
		a.mu.Lock()
		defer a.mu.Unlock()
		return a.panes[0].Running()
	}
	waitFor(t, "명령이 실행 중이어야 한다", running)

	keys := keyboard{app: a}
	closeKeys := []byte(commandKey + "w")
	asks := func(when string) {
		t.Helper()
		keys.press(closeKeys)
		if keys.asked != a.panes[0] || a.notice == "" {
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
	expect(t, a, 0, 0)
}

// 칸이 닫히는 동안 창 크기가 바뀌어도, 이미 닫힌 칸을 만지면 안 된다. go test -race로 돌려야 잡을 수 있다.
func TestResizeWhileClosing(t *testing.T) {
	a := startApp(t, 80)
	for range 10 {
		a.addPane()
		a.send([]byte("exit\r"))
		for i := 0; i < 5000 && paneCount(a) > 2; i++ {
			a.resize(80+30*(i%2), 24) // 모든 칸의 너비가 매번 바뀐다
		}
		expect(t, a, 2, 0)
	}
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
	moved := func(a *app) bool { return a.focus == 1 && paneCount(a) == 2 }
	added := func(a *app) bool { return paneCount(a) == 3 }
	left := func(a *app) bool { return len(a.leave) == 1 }
	for key, worked := range map[string]func(*app) bool{
		"\x1b[C": moved, "\x1bOC": moved, "\x1b[1;5C": moved,
		"n": added, "N": added, "ㅜ": added, "\x0e": added,
		"/": (*app).searching, "\x1f": (*app).searching,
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
	got := split(3, equalShares(5))
	want := []int{1, 1, 1, 1, 1}
	if !slices.Equal(got, want) {
		t.Errorf("split(3, 똑같은 몫 5개) = %v, 기대한 값 %v", got, want)
	}
}

func paneWidths(a *app) []int {
	a.mu.Lock()
	defer a.mu.Unlock()
	var widths []int
	for _, p := range a.panes {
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
	a := startApp(t, 81)
	keys := keyboard{app: a}
	keys.press([]byte(commandKey + "r" + strings.Repeat("\x1b[C", 50)))
	expectWidths(t, a, "끝까지 넓힘", 80-minPaneWidth, minPaneWidth)
	if a.notice == "" || a.notice == resizeGuide {
		t.Errorf("더 넓힐 수 없다고 알려 줘야 하는데 %q", a.notice)
	}
	keys.press([]byte(strings.Repeat("\x1b[D", 50)))
	expectWidths(t, a, "끝까지 좁힘", minPaneWidth, 80-minPaneWidth)

	// 좁혀 둔 칸이 있어도 창에 자리가 있으면 새 칸을 만들 수 있어야 한다.
	keys.press([]byte("\r"))
	a.addPane()
	expectWidths(t, a, "좁혀 둔 채로 새 칸", 26, 27, 26)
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
		return strings.Contains(a.panes[0].Screen.Render(), "42ok")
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
