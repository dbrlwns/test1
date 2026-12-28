package pane

import (
	"image"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Scroll은 칸을 위로 올려 보는 화면이다. 올려 보기 시작한 순간의 글을 통째로 베껴 두므로,
// 그 뒤에 셸이 무엇을 출력하거나 지워도 보고 있던 글이 움직이지 않는다.
type Scroll struct {
	rows          []row // 지나간 줄부터 지금 화면의 맨 아랫줄까지
	width, height int
	top           int // 칸의 맨 위에 보이는 줄
	line          int // 지금 있는 줄
	from          int // 고르기 시작한 줄. 고르는 중이 아니면 -1
}

// row는 화면의 한 줄이다.
type row struct {
	styled string // 색까지 든 글자
	text   string // 복사할 글자
	joined bool   // 너무 길어서 다음 줄로 이어진다
}

// StartScroll은 올려 보기를 시작하고, 한 쪽 위로 올라간다.
func (p *Pane) StartScroll() {
	screen := p.Screen
	s := &Scroll{width: screen.Width(), height: screen.Height(), from: -1}
	first := 0
	if !screen.IsAltScreen() { // 화면 전체를 쓰는 프로그램에는 지나간 줄이 없다
		first = -screen.ScrollbackLen()
	}
	rendered := strings.Split(screen.Render(), "\n")
	last := screen.Width() - 1
	for y := first; y < screen.Height(); y++ {
		r := row{text: screen.Text(image.Pt(0, y), image.Pt(last, y))}
		if y < 0 {
			r.styled = screen.Scrollback().Line(screen.ScrollbackLen() + y).Render()
		} else {
			r.styled = rendered[y]
		}
		if y < screen.Height()-1 { // 이어진 줄이면 화면 표가 줄바꿈 없이 붙여서 돌려준다
			r.joined = !strings.Contains(screen.Text(image.Pt(last, y), image.Pt(0, y+1)), "\n")
		}
		s.rows = append(s.rows, r)
	}
	s.top = len(s.rows) - s.height
	s.line = s.top
	s.Page(-1)
	p.Scroll = s
}

// Move는 step줄만큼 옮겨 간다. 음수면 위로 간다. 화면 밖으로 나가면 화면도 따라간다.
func (s *Scroll) Move(step int) {
	s.line = min(max(s.line+step, 0), len(s.rows)-1)
	s.top = min(max(s.top, s.line-s.height+1), s.line)
}

// Page는 화면을 step쪽만큼 넘긴다. 어디까지 읽었는지 알 수 있게 한 줄은 겹친다.
func (s *Scroll) Page(step int) {
	lines := step * max(s.height-1, 1)
	s.top = min(max(s.top+lines, 0), len(s.rows)-s.height)
	s.Move(lines)
}

// Selecting은 여러 줄을 고르는 중인지 알려 준다.
func (s *Scroll) Selecting() bool { return s.from >= 0 }

// Select는 지금 있는 줄부터 고르기 시작하거나, 고르던 것을 취소한다.
func (s *Scroll) Select(on bool) {
	s.from = -1
	if on {
		s.from = s.line
	}
}

// selected는 고른 줄의 처음과 끝이다. 고르는 중이 아니면 지금 있는 줄이다.
// 너무 길어서 여러 줄에 걸친 줄은 하나로 보고 통째로 고른다. 그래야 긴 주소나 명령이 잘리지 않는다.
func (s *Scroll) selected() (from, to int) {
	from, to = s.line, s.line
	if s.Selecting() {
		from, to = min(s.from, s.line), max(s.from, s.line)
	}
	for from > 0 && s.rows[from-1].joined {
		from--
	}
	for s.rows[to].joined {
		to++
	}
	return from, to
}

// Text는 고른 줄의 글자다. 화면이 좁아서 나뉜 줄은 다시 잇는다.
func (s *Scroll) Text() string {
	var text strings.Builder
	from, to := s.selected()
	for _, r := range s.rows[from : to+1] {
		text.WriteString(r.text)
		if !r.joined {
			text.WriteByte('\n')
		}
	}
	return strings.TrimRight(text.String(), " \n")
}

// Draw는 칸에 보이는 줄들을 만든다. 복사할 줄은 색을 뒤집는다.
func (s *Scroll) Draw() (lines []string) {
	from, to := s.selected()
	for y := s.top; y < s.top+s.height; y++ {
		line := ansi.Truncate(s.rows[y].styled, s.width, "")
		if from <= y && y <= to {
			line = "\x1b[7m" + ansi.Strip(line)
		}
		lines = append(lines, line+strings.Repeat(" ", max(s.width-ansi.StringWidth(line), 0))+ansi.ResetStyle)
	}
	return lines
}
