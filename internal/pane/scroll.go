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

	// ByLine은 키보드로 줄을 고르는 중이라는 뜻이다. 거짓이면 휠로 올려 보거나 마우스로 끌고 있다.
	ByLine bool
	line   int // 지금 있는 줄
	from   int // 고르기 시작한 줄. 고르는 중이 아니면 -1

	unit       Unit // 마우스로 고르는 단위. 고르는 중이 아니면 0
	start, end cell // 마우스를 누른 자리와 지금 있는 자리
}

// Unit은 마우스로 고르는 단위다. 값은 이어서 누른 횟수와 같다.
type Unit int

const (
	Letters Unit = iota + 1
	Words
	Lines
)

// cell은 글자 하나의 자리다. y는 rows에서 몇 번째 줄인지다.
type cell struct{ x, y int }

// row는 화면의 한 줄이다.
type row struct {
	styled string // 색까지 든 글자
	text   string // 복사할 글자
	joined bool   // 너무 길어서 다음 줄로 이어진다
}

// StartScroll은 올려 보기를 시작한다. 아직 맨 아래에 있다.
func (p *Pane) StartScroll() {
	s := &Scroll{rows: p.rows(), width: p.Screen.Width(), height: p.Screen.Height(), from: -1}
	s.top = len(s.rows) - s.height
	p.Scroll = s
}

// rows는 지나간 줄부터 지금 화면의 맨 아랫줄까지 베낀다.
func (p *Pane) rows() (rows []row) {
	screen := p.Screen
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
		rows = append(rows, r)
	}
	return rows
}

// Roll은 화면을 step줄만큼 굴린다. 음수면 위로 간다.
func (s *Scroll) Roll(step int) {
	s.top = min(max(s.top+step, 0), len(s.rows)-s.height)
	s.line = min(max(s.line, s.top), s.top+s.height-1)
}

// AtBottom은 맨 아래까지 내려왔는지 알려 준다.
func (s *Scroll) AtBottom() bool { return s.top == len(s.rows)-s.height }

// ---- 키보드로 줄 고르기 ----

// StartLines는 화면의 맨 윗줄에서 줄 고르기를 시작한다.
func (s *Scroll) StartLines() {
	s.ByLine, s.line, s.from = true, s.top, -1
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

// ---- 마우스로 고르기 ----

// Drag는 마우스를 누른 자리(startX, startY)부터 고르기 시작한다. 자리는 칸의 왼쪽 위에서 센다.
func (s *Scroll) Drag(startX, startY int, unit Unit) {
	s.unit = unit
	s.start = cell{startX, s.top + startY}
	s.end = s.start
}

// DragTo는 (x, y)까지 고른다. 칸의 위나 아래로 벗어나면 벗어난 만큼 화면을 굴린다.
func (s *Scroll) DragTo(x, y int) {
	if y < 0 {
		s.Roll(y)
	} else if y >= s.height {
		s.Roll(y - s.height + 1)
	}
	s.end = cell{min(max(x, 0), s.width-1), s.top + min(max(y, 0), s.height-1)}
}

// Dragging은 마우스로 고르는 중인지 알려 준다.
func (s *Scroll) Dragging() bool { return s.unit != 0 }

// Drop은 마우스로 고르기를 끝낸다.
func (s *Scroll) Drop() { s.unit = 0 }

// ---- 고른 글자 ----

// selected는 고른 글자의 처음과 끝이다. 고른 것이 없으면 ok가 거짓이다.
func (s *Scroll) selected() (from, to cell, ok bool) {
	switch {
	case s.Dragging():
		from, to = s.start, s.end
		if to.y < from.y || to.y == from.y && to.x < from.x {
			from, to = to, from
		}
	case s.Selecting():
		from, to = cell{0, min(s.from, s.line)}, cell{0, max(s.from, s.line)}
	case s.ByLine:
		from, to = cell{0, s.line}, cell{0, s.line}
	default:
		return from, to, false
	}
	switch s.unit {
	case Letters: // 두 칸을 차지하는 글자는 반만 고를 수 없다
		for from.x > 0 && s.at(from) == "" {
			from.x--
		}
		for to.x < s.width-1 && s.at(cell{to.x + 1, to.y}) == "" {
			to.x++
		}
	case Words:
		if !separates(s.at(from)) {
			for prev, ok := s.before(from); ok && !separates(s.at(prev)); prev, ok = s.before(from) {
				from = prev
			}
		}
		if !separates(s.at(to)) {
			for next, ok := s.after(to); ok && !separates(s.at(next)); next, ok = s.after(to) {
				to = next
			}
		}
	default:
		// 너무 길어서 여러 줄에 걸친 줄은 하나로 보고 통째로 고른다. 그래야 긴 주소나 명령이 잘리지 않는다.
		for from.y > 0 && s.rows[from.y-1].joined {
			from.y--
		}
		for s.rows[to.y].joined {
			to.y++
		}
		from.x, to.x = 0, s.width-1
	}
	return from, to, true
}

// before와 after는 바로 앞뒤의 자리다. 나뉜 줄은 이어서 본다. 줄이 끝났으면 ok가 거짓이다.
func (s *Scroll) before(c cell) (prev cell, ok bool) {
	if c.x > 0 {
		return cell{c.x - 1, c.y}, true
	}
	return cell{s.width - 1, c.y - 1}, c.y > 0 && s.rows[c.y-1].joined
}

func (s *Scroll) after(c cell) (next cell, ok bool) {
	if c.x < s.width-1 {
		return cell{c.x + 1, c.y}, true
	}
	return cell{0, c.y + 1}, s.rows[c.y].joined
}

// separates는 낱말이 여기서 끝나는지 알려 준다. 주소와 폴더 이름에 쓰는 글자(/ . - _ :)에서는 끝나지 않는다.
func separates(letter string) bool {
	return letter != "" && strings.Contains(" \t()[]{}<>\"'`|,;│", letter)
}

// at은 c에 있는 글자다. 앞 글자에 딸린 자리는 비어 있고, 글자가 없는 자리는 빈칸이다.
func (s *Scroll) at(c cell) string {
	letters := s.rows[c.y].letters()
	if c.x < len(letters) {
		return letters[c.x]
	}
	if s.rows[c.y].joined { // 두 칸짜리 글자가 들어가지 못해 남은 자리다
		return ""
	}
	return " "
}

// letters는 줄의 글자를 자리마다 하나씩 나눈다. 한글처럼 두 칸을 차지하면 둘째 자리는 비워 둔다.
func (r row) letters() (letters []string) {
	for text := r.text; text != ""; {
		letter, width := ansi.FirstGraphemeCluster(text, ansi.GraphemeWidth)
		text = text[len(letter):]
		letters = append(letters, letter)
		for range width - 1 {
			letters = append(letters, "")
		}
	}
	return letters
}

// Text는 고른 글자다. 화면이 좁아서 나뉜 줄은 다시 잇는다.
func (s *Scroll) Text() string {
	from, to, ok := s.selected()
	if !ok {
		return ""
	}
	var text strings.Builder
	for y := from.y; y <= to.y; y++ {
		letters := s.rows[y].letters()
		left, right := s.span(y, from, to)
		text.WriteString(strings.Join(letters[min(left, len(letters)):min(right, len(letters))], ""))
		if !s.rows[y].joined {
			text.WriteByte('\n')
		}
	}
	return strings.TrimRight(text.String(), " \n")
}

// span은 y번째 줄에서 고른 자리다. right는 고르지 않은 첫 자리다.
func (s *Scroll) span(y int, from, to cell) (left, right int) {
	right = s.width
	if y == from.y {
		left = from.x
	}
	if y == to.y {
		right = to.x + 1
	}
	return left, right
}

// Draw는 칸에 보이는 줄들을 만든다. 복사할 글자는 색을 뒤집는다.
func (s *Scroll) Draw() (lines []string) {
	from, to, ok := s.selected()
	for y := s.top; y < s.top+s.height; y++ {
		line := ansi.Truncate(s.rows[y].styled, s.width, "") + ansi.ResetStyle
		line += strings.Repeat(" ", max(s.width-ansi.StringWidth(line), 0))
		if ok && from.y <= y && y <= to.y {
			left, right := s.span(y, from, to)
			chosen := "\x1b[7m" + ansi.Strip(ansi.Cut(line, left, right)) + ansi.ResetStyle
			if left > 0 {
				chosen = ansi.Cut(line, 0, left) + ansi.ResetStyle + chosen
			}
			if right < s.width {
				chosen += ansi.Cut(line, right, s.width) + ansi.ResetStyle
			}
			line = chosen
		}
		lines = append(lines, line)
	}
	return lines
}
