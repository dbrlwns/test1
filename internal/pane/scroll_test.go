package pane

import (
	"fmt"
	"strings"
	"testing"

	"charm.land/cvt"
	"github.com/charmbracelet/x/ansi"
)

// scrolled는 output이 나온 칸(너비 20, 높이 5)을 올려 본다. 셸은 띄우지 않는다.
func scrolled(output string) *Pane {
	p := &Pane{Screen: cvt.NewEmulator(20, 5)}
	p.Update([]byte(output))
	p.StartScroll()
	p.Scroll.StartLines()
	p.Scroll.Page(-1)
	return p
}

func numbers(from, to int) string {
	var lines []string
	for i := from; i <= to; i++ {
		lines = append(lines, fmt.Sprint(i))
	}
	return strings.Join(lines, "\r\n")
}

// shown은 보이는 줄을 빈칸으로 잇는다. 색이 뒤집힌 줄은 []로 감싼다.
func shown(t *testing.T, s *Scroll) string {
	t.Helper()
	var out []string
	for _, line := range s.Draw() {
		if width := ansi.StringWidth(line); width != 20 {
			t.Errorf("줄의 너비가 %d: %q", width, line)
		}
		text := strings.TrimSpace(ansi.Strip(line))
		if strings.HasPrefix(line, "\x1b[7m") {
			text = "[" + text + "]"
		}
		out = append(out, text)
	}
	return strings.Join(out, " ")
}

func TestScroll(t *testing.T) {
	p := scrolled(numbers(1, 20))
	s := p.Scroll
	check := func(when, want string) {
		t.Helper()
		if got := shown(t, s); got != want {
			t.Fatalf("%s: %q, 기대한 값 %q", when, got, want)
		}
	}
	check("열면 한 쪽 위로 간다", "[12] 13 14 15 16")
	s.Move(-1)
	check("한 줄 위로", "[11] 12 13 14 15")
	p.Update([]byte("\r\n" + numbers(21, 40) + "\x1b[2J\x1b[3J"))
	check("새로 출력하거나 지워도 그대로다", "[11] 12 13 14 15")
	s.Page(-10)
	check("맨 위", "[1] 2 3 4 5")
	s.Move(+3)
	s.Select(true)
	s.Move(+2)
	check("고르면서 내려가면 화면도 따라온다", "2 3 [4] [5] [6]")
	if got := s.Text(); got != "4\n5\n6" {
		t.Errorf("복사할 글이 %q", got)
	}
	s.Select(false)
	check("고르기를 취소하면 지금 줄만", "2 3 4 5 [6]")
	s.Page(+10)
	check("맨 아래", "16 17 18 19 [20]")
}

// 칸이 좁아 여러 줄로 나뉜 줄은, 어느 줄에서 복사해도 하나로 이어져야 한다. 한글은 두 칸을 차지해서 줄 끝에 빈칸이 남을 수 있다.
func TestScrollJoinsWrappedLines(t *testing.T) {
	long := "a" + strings.Repeat("가나다라마바사아자차", 3) + "끝"
	s := scrolled("before\r\n" + long + "\r\nafter  \r\n\r\n").Scroll
	for range 2 { // before의 다음 줄, 그다음 줄
		s.Move(+1)
		if got := s.Text(); got != long {
			t.Errorf("이어진 줄이 %q, 기대한 값 %q", got, long)
		}
	}
	s.Page(-1)
	s.Select(true)
	s.Page(+3)
	if got := s.Text(); got != "before\n"+long+"\nafter" {
		t.Errorf("전체가 %q", got)
	}
}

func TestScrollShortAndFullScreen(t *testing.T) {
	if got := shown(t, scrolled("hi").Scroll); got != "[hi]    " {
		t.Errorf("지나간 줄이 없을 때 %q", got)
	}
	// vim처럼 화면 전체를 쓰는 동안에는, 그 전에 셸이 출력한 글이 섞이면 안 된다.
	if got := shown(t, scrolled(numbers(1, 20)+"\x1b[?1049h\x1b[Hvim").Scroll); got != "[vim]    " {
		t.Errorf("화면 전체를 쓸 때 %q", got)
	}
}

func BenchmarkStartScroll(b *testing.B) {
	p := &Pane{Screen: cvt.NewEmulator(200, 50)}
	p.Update([]byte(strings.Repeat("\x1b[32m2026-12-29\x1b[0m 빌드 로그 한 줄 build output line ok, a fairly long line of text\r\n", 11000)))
	for b.Loop() {
		p.StartScroll()
	}
}

// 마우스로 고른 글자. |는 칸의 끝이다. 너비는 20이다.
func TestDrag(t *testing.T) {
	p := &Pane{Screen: cvt.NewEmulator(20, 5)}
	p.Update([]byte("go build ./cmd (ok)\r\n" + // 첫 줄
		"한글 파일.txt  끝\r\n" + // 둘째 줄
		"see https://ttyl.dev/docs/start-here now")) // 셋째 줄과 넷째 줄로 나뉜다
	p.StartScroll()
	s := p.Scroll
	if got := shown(t, s); strings.Contains(got, "[") {
		t.Errorf("고르기 전에는 뒤집힌 줄이 없어야 하는데 %q", got)
	}
	for _, c := range []struct {
		what           string
		unit           Unit
		x, y, toX, toY int
		want           string
	}{
		{"한 줄의 일부", Letters, 3, 0, 7, 0, "build"},
		{"거꾸로 끌기", Letters, 7, 0, 3, 0, "build"},
		{"한글의 뒤쪽 반에서 시작해 앞쪽 반에서 끝내기", Letters, 1, 1, 5, 1, "한글 파"},
		{"두 줄", Letters, 9, 0, 3, 1, "./cmd (ok)\n한글"},
		{"줄 끝의 빈자리", Letters, 15, 1, 19, 1, "끝"},
		{"나뉜 줄", Letters, 4, 2, 2, 3, "https://ttyl.dev/do"},
		{"두 번 누르면 낱말", Words, 10, 0, 10, 0, "./cmd"},
		{"괄호는 낱말이 아니다", Words, 16, 0, 16, 0, "ok"},
		{"나뉜 주소의 앞쪽", Words, 10, 2, 10, 2, "https://ttyl.dev/docs/start-here"},
		{"나뉜 주소의 뒤쪽", Words, 2, 3, 2, 3, "https://ttyl.dev/docs/start-here"},
		{"두 번 누르고 끌기", Words, 4, 0, 10, 0, "build ./cmd"},
		{"세 번 누르면 나뉜 줄까지 통째로", Lines, 5, 3, 5, 3, "see https://ttyl.dev/docs/start-here now"},
		{"빈 곳", Letters, 3, 4, 9, 4, ""},
	} {
		s.Drag(c.x, c.y, c.unit)
		s.DragTo(c.toX, c.toY)
		if got := s.Text(); got != c.want {
			t.Errorf("%s: %q, 기대한 값 %q", c.what, got, c.want)
		}
		for _, line := range s.Draw() {
			if width := ansi.StringWidth(line); width != 20 {
				t.Errorf("%s: 줄의 너비가 %d: %q", c.what, width, line)
			}
		}
	}
	s.Drag(3, 0, Letters)
	s.DragTo(7, 0)
	if line := s.Draw()[0]; !strings.Contains(line, "\x1b[7mbuild\x1b[m") {
		t.Errorf("고른 글자만 뒤집혀야 하는데 %q", line)
	}
}

// 칸을 벗어나게 끌거나, 끄는 동안 휠을 굴리면 화면 밖의 줄까지 고를 수 있어야 한다.
func TestDragRolls(t *testing.T) {
	p := &Pane{Screen: cvt.NewEmulator(20, 5)}
	p.Update([]byte(numbers(1, 20)))
	p.StartScroll()
	s := p.Scroll
	s.Drag(1, 4, Letters)
	s.DragTo(0, -2)
	if got := s.Text(); got != "14\n15\n16\n17\n18\n19\n20" {
		t.Errorf("위로 벗어나게 끌었을 때 %q", got)
	}
	s.Roll(-100)
	s.DragTo(0, 0)
	if got := s.Text(); !strings.HasPrefix(got, "1\n2\n") || !strings.HasSuffix(got, "\n20") {
		t.Errorf("맨 위까지 굴렸을 때 %q", got)
	}
}

func TestMouseKeys(t *testing.T) {
	p := &Pane{Screen: cvt.NewEmulator(20, 5), Modes: map[ansi.Mode]bool{}}
	check := func(when string, got []byte, want string) {
		t.Helper()
		if string(got) != want {
			t.Errorf("%s: %q, 기대한 값 %q", when, got, want)
		}
	}
	check("마우스를 쓰지 않는 프로그램", p.MouseKeys(0, 3, 2, false), "")
	p.Modes[ansi.ModeMouseNormal] = true
	check("옛 방식으로 누르기", p.MouseKeys(0, 3, 2, false), "\x1b[M $#")
	check("옛 방식으로 떼기", p.MouseKeys(0, 3, 2, true), "\x1b[M#$#")
	check("끄는 신호는 받지 않는다고 했다", p.MouseKeys(32, 3, 2, false), "")
	p.Modes[ansi.ModeMouseButtonEvent], p.Modes[ansi.ModeMouseExtSgr] = true, true
	check("끌기", p.MouseKeys(32, 3, 2, false), "\x1b[<32;4;3M")
	check("칸 밖에서 떼기", p.MouseKeys(0, 99, -7, true), "\x1b[<0;20;1m")
}
