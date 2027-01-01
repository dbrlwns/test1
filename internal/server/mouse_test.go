package server

import (
	"fmt"
	"image"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"ttyl/internal/pane"
)

// 단추 값
const (
	leftButton = 0
	wheelUp    = 64
	wheelDown  = 65
)

func push(button, x, y int) string        { return fmt.Sprintf("\x1b[<%d;%d;%dM", button, x+1, y+1) }
func release(x, y int) string             { return fmt.Sprintf("\x1b[<0;%d;%dm", x+1, y+1) }
func drag(x, y, toX, toY int) string      { return hold(x, y, toX, toY) + release(toX, toY) }
func hold(x, y, toX, toY int) string      { return push(leftButton, x, y) + push(motion, toX, toY) }
func click(x, y int) string               { return push(leftButton, x, y) + release(x, y) }
func scrollOf(a *app, i int) *pane.Scroll { return a.active.panes[i].Scroll }

func bottomLine(a *app) string {
	a.frame()
	a.mu.Lock()
	defer a.mu.Unlock()
	return ansi.Strip(a.drawn[a.rows-1])
}

func TestDragCopies(t *testing.T) {
	a := startShell(t, silent, 81) // 40 + 구분선 + 40
	copied := fakeClipboard(t)
	keys := keyboard{app: a}
	show(a, a.active.panes[0], "left one\r\nleft two")
	show(a, a.active.panes[1], "right one\r\nright two")

	keys.press([]byte(hold(47, 0, 49, 1)))
	if a.active.focus != 1 || !strings.Contains(bottomLine(a), dragGuide) {
		t.Errorf("누른 칸이 선택되고 안내가 보여야 하는데 %d번째 칸, %q", a.active.focus, bottomLine(a))
	}
	show(a, a.active.panes[1], "\x1b[2J") // 끄는 동안 출력이 바뀌어도 고르던 글자는 그대로다
	keys.press([]byte(release(49, 1)))
	if copied() != "one\nright two" { // 옆 칸의 글자가 섞이면 안 된다
		t.Errorf("복사한 글이 %q", copied())
	}
	if scrollOf(a, 1) != nil || !strings.Contains(bottomLine(a), "2줄을 복사했어요") {
		t.Errorf("복사하면 지금 화면으로 돌아오고 알려 줘야 하는데 %q", bottomLine(a))
	}

	keys.press([]byte(click(5, 0)))
	if a.active.focus != 0 || copied() != "one\nright two" {
		t.Error("누르기만 하면 칸만 옮겨 가고, 복사하지 않아야 한다")
	}
	keys.press([]byte(drag(5, 10, 20, 12)))
	if copied() != "one\nright two" {
		t.Error("빈 곳을 끌어도 클립보드를 비우면 안 된다")
	}
	double := click(6, 1) + click(6, 1)
	keys.press([]byte(double))
	if copied() != "two" {
		t.Errorf("두 번 누르면 낱말이 복사돼야 하는데 %q", copied())
	}
	keys.press([]byte(click(6, 1)))
	if copied() != "left two" {
		t.Errorf("세 번 누르면 줄이 복사돼야 하는데 %q", copied())
	}

	// 빨리 끌면 신호가 나뉘어 올 수 있다. 조각이 셸에 입력되면 안 된다.
	split := drag(0, 1, 3, 1)
	for at := len("\x1b[<"); at < len(split); at++ {
		if tail := split[strings.LastIndex(split[:at], "\x1b"):at]; len(tail) < 3 {
			continue // Esc만 오면 사용자가 누른 Esc와 구별할 수 없다
		}
		show(a, a.active.panes[0], "\x1b[2J\x1b[H\r\n"+fmt.Sprintf("%04d", at))
		keys.press([]byte(split[:at]))
		keys.press([]byte(split[at:]))
		if want := fmt.Sprintf("%04d", at); copied() != want {
			t.Errorf("%d번째에서 나뉜 신호를 읽지 못했다: 복사한 글 %q", at, copied())
		}
	}
}

func TestWheel(t *testing.T) {
	a := startShell(t, silent, 81)
	copied := fakeClipboard(t)
	keys := keyboard{app: a}
	left, right := a.active.panes[0], a.active.panes[1]
	var lines strings.Builder
	for i := range 60 {
		fmt.Fprintf(&lines, "%02d\r\n", i)
	}
	show(a, right, lines.String())
	top := func() string { return strings.TrimSpace(ansi.Strip(right.Scroll.Draw()[0])) } // 맨 아래에서는 38

	keys.press([]byte(push(wheelUp, 5, 5)))
	if left.Scroll != nil {
		t.Error("지나간 줄이 없으면 올려 볼 것도 없다")
	}
	keys.press([]byte(push(wheelUp, 60, 5) + push(wheelUp, 60, 5)))
	if a.active.focus != 0 || right.Scroll == nil || top() != "32" {
		t.Fatal("선택된 칸이 아니라 마우스가 놓인 칸이 여섯 줄 올라가야 한다")
	}
	keys.press([]byte(push(wheelDown, 60, 5) + push(wheelDown, 60, 5)))
	if right.Scroll != nil {
		t.Error("맨 아래까지 내리면 지금 화면으로 돌아와야 한다")
	}

	// 끄는 동안 휠을 굴리면 화면 밖까지 고른다.
	keys.press([]byte(hold(42, 1, 41, 0) + push(wheelUp, 41, 0) + release(41, 0)))
	if want := "35\n36\n37\n38\n39"; copied() != want {
		t.Errorf("복사한 글이 %q, 기대한 값 %q", copied(), want)
	}
	if right.Scroll == nil || !strings.Contains(bottomLine(a), "5줄") {
		t.Error("올려 둔 채로 복사하면 그 자리에 있어야 한다")
	}
	keys.press([]byte("hello"))
	waitFor(t, "입력하면 돌아오고, 입력한 글자도 사라지지 않아야 한다", func() bool {
		a.mu.Lock()
		defer a.mu.Unlock()
		return right.Scroll == nil && strings.Contains(right.Screen.Render(), "hello")
	})

	keys.press([]byte(push(wheelUp, 60, 5) + commandKey + "u"))
	if !a.scrolling() || top() != "13" { // 38 - 3 - 22
		t.Errorf("휠로 올린 자리에서 이어서 줄을 고를 수 있어야 하는데 맨 윗줄이 %q", top())
	}
}

// 칸 안의 프로그램이 마우스를 쓰면 그대로 넘긴다. 자리는 그 칸의 왼쪽 위부터 센다.
func TestMouseGoesToProgram(t *testing.T) {
	a := startShell(t, silent, 81)
	keys := keyboard{app: a}
	right := a.active.panes[1]
	received := func(want string) {
		t.Helper()
		waitFor(t, "프로그램이 "+want+"를 받아야 한다", func() bool {
			a.mu.Lock()
			defer a.mu.Unlock()
			return strings.Contains(strings.ReplaceAll(right.Screen.Render(), "\n", ""), want) // 터미널이 받은 신호를 ^[로 보여 준다
		})
	}
	show(a, right, "\x1b[?1049h\x1b[H")
	keys.press([]byte(push(wheelUp, 45, 3)))
	received("^[[A^[[A^[[A") // less처럼 마우스를 모르는 프로그램은 방향키를 받는다

	show(a, right, "\x1b[2J\x1b[H\x1b[?1002h\x1b[?1006h")
	keys.press([]byte(hold(43, 1, 44, 2) + release(10, 2) + push(wheelDown, 43, 1)))
	received("^[[<0;3;2M^[[<32;4;3M^[[<0;1;3m^[[<65;3;2M")
	if a.active.focus != 1 || right.Scroll != nil {
		t.Error("그 칸이 선택되고, ttyl은 글자를 고르지 않아야 한다")
	}

	// 셸이 무언가 출력하면 watch도 표시를 지우므로, 셸에 쓰지 않고 표시만 본다.
	a.mu.Lock()
	defer a.mu.Unlock()
	a.active.focus = 0
	right.Alert = alertWaiting
	keys.handle(mouse{x: 43})
	if a.active.focus != 1 || right.Alert == "" {
		t.Error("다른 칸에서 보러 오기만 했으면, 기다린다는 표시가 남아야 한다")
	}
	keys.handle(mouse{x: 43})
	if right.Alert != alertWorking {
		t.Error("와 있는 칸을 누르면 답한 것이므로 다시 일하는 표시여야 한다")
	}
}

func TestMouseMovesThings(t *testing.T) {
	a := startShell(t, silent, 81)
	keys := keyboard{app: a}
	keys.press([]byte(drag(40, 5, 50, 5)))
	expectWidths(t, a, "구분선을 오른쪽으로", 50, 30)
	keys.press([]byte(drag(50, 5, 0, 5)))
	expectWidths(t, a, "끝까지 왼쪽으로", minPaneWidth, 80-minPaneWidth)

	keys.press([]byte(commandKey + "s")) // 위아래로 11줄씩
	keys.press([]byte(drag(30, 11, 30, 6)))
	if height := a.active.panes[0].Screen.Height(); height != 6 {
		t.Errorf("가로 구분선을 여섯째 줄로 옮겼는데 위 칸의 높이가 %d", height)
	}
	keys.press([]byte(click(30, 15)))
	if a.active.focus != 1 {
		t.Error("아래 칸을 누르면 선택돼야 한다")
	}

	first := a.active
	keys.press([]byte(commandKey + "t"))
	a.frame() // 탭 줄을 그려야 어디에 어떤 탭이 있는지 정해진다
	keys.press([]byte(click(2, 0)))
	if a.active != first {
		t.Error("탭을 누르면 그 탭으로 가야 한다")
	}
	keys.press([]byte(click(80, 0)))
	if a.active != first {
		t.Error("탭 줄의 빈 곳을 눌러도 아무 일이 없어야 한다")
	}
}

// 구분선을 이리저리 끌어도 프롬프트 조각이 쌓이거나, 위의 출력과 입력하던 명령이 사라지면 안 된다.
func TestDividerKeepsPrompt(t *testing.T) {
	a := startZsh(t)
	keys := keyboard{app: a}
	left := a.active.panes[0]
	shows := func(what string, ok func(text string) bool) {
		t.Helper()
		var text string
		for range 300 {
			a.mu.Lock()
			text = left.Screen.Text(image.Pt(0, -left.Screen.ScrollbackLen()), image.Pt(left.Screen.Width()-1, left.Screen.Height()-1))
			a.mu.Unlock()
			if ok(text) {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("%s:\n%s", what, text)
	}
	keys.press([]byte("PROMPT='long''prompt-that-wraps '; RPROMPT='ri''ght'; clear; echo out''put\r"))
	shows("프롬프트가 바뀌어야 한다", func(text string) bool {
		return strings.Contains(text, "output\n") && strings.Contains(text, "longprompt") && strings.Contains(text, "right")
	})
	shake := func(to ...int) {
		at := left.Screen.Width()
		keys.press([]byte(push(leftButton, at, 5)))
		for _, x := range to {
			for at != x {
				at += max(-3, min(x-at, 3))
				keys.press([]byte(push(motion, at, 5)))
				time.Sleep(10 * time.Millisecond)
			}
		}
		keys.press([]byte(release(at, 5)))
	}
	below := func(text string) string { // 줄이 어디에서 나뉘었든 같게 본다
		_, text, _ = strings.Cut(text, "output\n")
		return strings.Join(strings.Fields(text), " ")
	}
	shake(60, 12, 50, 12, 14, 12)
	shows("좁혀도 프롬프트는 하나만, 출력은 그대로 있어야 한다", func(text string) bool {
		return below(text) == "longprompt-that-wraps" || below(text) == "longprompt-that-wraps right"
	})
	keys.press([]byte("echo half-typed"))
	shake(60, 12, 39)
	shows("입력하던 명령도 그대로 있어야 한다", func(text string) bool {
		return below(text) == "longprompt-that-wraps echo half-typed"
	})

	// 명령이 실행 중이면 그 출력은 지우지 않는다.
	keys.press([]byte("\x15printf 'still''-here'; sleep 30\r"))
	shows("명령의 출력이 보여야 한다", func(text string) bool { return strings.Contains(text, "still-here") })
	keys.press([]byte(drag(39, 5, 20, 5)))
	shows("실행 중인 명령의 출력은 남아야 한다", func(text string) bool { return strings.Contains(text, "still-here") })
}

// 터미널에 마우스를 달라고 하는 때는, 켜 두었고 칸이 보일 때뿐이다.
func TestMouseOnlyWhenNeeded(t *testing.T) {
	a := startShell(t, silent, 80)
	keys := keyboard{app: a}
	takes := func(when string, want bool) {
		t.Helper()
		if got := strings.Contains(string(a.frame()), "\x1b[?1002;1006h"); got != want {
			t.Errorf("%s: 마우스를 받는지가 %v, 기대한 값 %v", when, got, want)
		}
	}
	takes("처음", true)
	keys.press([]byte(commandKey + "?"))
	takes("단축키 화면", false)
	keys.press([]byte("x" + commandKey + "m"))
	takes("껐을 때", false)
	keys.press([]byte(commandKey + "m"))
	takes("다시 켰을 때", true)

	// 누르고 있는 동안 칸이 닫혀도 탈이 없어야 한다.
	keys.press([]byte(hold(5, 5, 8, 8) + commandKey + "w"))
	expect(t, a, 1, 0)
	keys.press([]byte(push(motion, 9, 9) + release(9, 9)))
}
