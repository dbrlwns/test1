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
