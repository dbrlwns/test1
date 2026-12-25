package server

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"

	"exgo/internal/history"
)

// search는 Ctrl+B / 로 여는 기록 검색 화면이다. 목록을 보여 주다가, 하나를 고르면 그 출력을 보여 준다.
type search struct {
	history *history.History
	word    string
	found   []history.Command
	chosen  int
	err     error

	reading bool   // 고른 명령의 출력을 읽는 중
	output  string // 읽고 있는 출력
	top     int    // 화면 맨 위에 보이는 출력 줄. -1이면 찾는 말이 처음 나오는 곳으로 간다.
}

func newSearch(h *history.History) *search {
	s := &search{history: h}
	s.find()
	return s
}

func (s *search) find() {
	s.found, s.err = s.history.Find(s.word)
	s.chosen = 0
}

// key는 키 하나를 처리한다. 검색 화면을 닫아야 하면 true를 돌려준다.
func (s *search) key(key string) (closed bool) {
	step := 0
	switch key {
	case "\x1b", "\x03": // Esc, Ctrl+C
		closed = !s.reading
		s.reading = false
		return closed
	case "\x1b[A", "\x1bOA": // ↑
		step = -1
	case "\x1b[B", "\x1bOB": // ↓
		step = +1
	case "\x1b[5~": // Page Up
		step = -10
	case "\x1b[6~": // Page Down
		step = +10
	}
	if s.reading {
		s.top = max(s.top+step, 0)
		return false
	}

	switch {
	case step != 0:
		s.chosen = max(min(s.chosen+step, len(s.found)-1), 0)
	case key == "\r":
		if len(s.found) > 0 {
			s.output, s.err = s.history.Output(s.found[s.chosen].ID)
			s.reading, s.top = s.err == nil, -1
		}
	case key == "\x7f" || key == "\b":
		_, size := utf8.DecodeLastRuneInString(s.word)
		s.word = s.word[:len(s.word)-size]
		s.find()
	default:
		if r, size := utf8.DecodeRuneInString(key); size == len(key) && r != utf8.RuneError && unicode.IsPrint(r) {
			s.word += key
			s.find()
		}
	}
	return false
}

// draw는 창을 가득 채우는 줄들과 커서가 놓일 열을 만든다. 커서는 항상 첫 줄에 있다.
func (s *search) draw(cols, rows int) (lines []string, cursor int) {
	title := " 기록 검색: " + s.word
	help := " ↑↓ 고르기 · Enter 출력 보기 · Esc 닫기"
	var body []string
	if s.reading {
		c := s.found[s.chosen]
		title = fmt.Sprintf(" %s  $ %s   (%s)", result(c), oneLine(c.Text), c.Directory)
		help = " ↑↓ PageUp PageDown 넘기기 · Esc 목록으로"
		body = s.drawOutput(cols, max(rows-2, 0))
	} else {
		body = s.drawList(cols, max(rows-2, 0))
	}

	lines = append(lines, "\x1b[1m"+fit(title, cols)+ansi.ResetStyle)
	lines = append(lines, body...)
	for len(lines) < rows-1 {
		lines = append(lines, fit("", cols))
	}
	lines = append(lines, "\x1b[7m"+fit(help, cols)+ansi.ResetStyle)
	return lines, min(ansi.StringWidth(title), cols-1)
}

func (s *search) drawList(cols, rows int) (lines []string) {
	switch {
	case s.err != nil:
		return []string{fit(" 기록을 읽지 못했어요: "+s.err.Error(), cols)}
	case len(s.found) == 0:
		return []string{fit(" 찾은 기록이 없어요", cols)}
	}
	first := max(s.chosen-rows+1, 0) // 고른 줄이 항상 보이게
	for i := first; i < min(first+rows, len(s.found)); i++ {
		c := s.found[i]
		line := fit(fmt.Sprintf(" %s  %s  %s", c.StartedAt.Format("01/02 15:04"), fit(result(c), 9), oneLine(c.Text)), cols)
		if i == s.chosen {
			line = "\x1b[7m" + line + ansi.ResetStyle
		} else if c.ExitCode != 0 {
			line = "\x1b[31m" + line + ansi.ResetStyle
		}
		lines = append(lines, line)
	}
	return lines
}

func (s *search) drawOutput(cols, rows int) (lines []string) {
	if s.output == "" {
		return []string{fit(" (화면에 남은 출력이 없어요)", cols)}
	}
	word := strings.ToLower(history.Clean(s.word))
	matches := func(line string) bool { return word != "" && strings.Contains(strings.ToLower(line), word) }

	all := strings.Split(ansi.Hardwrap(s.output, cols, true), "\n")
	if s.top < 0 {
		s.top = 0
		for i, line := range all {
			if matches(line) {
				s.top = i
				break
			}
		}
	}
	s.top = min(s.top, max(len(all)-rows, 0))
	for _, line := range all[s.top:min(s.top+rows, len(all))] {
		if matches(line) {
			lines = append(lines, "\x1b[33m"+fit(line, cols)+ansi.ResetStyle)
		} else {
			lines = append(lines, fit(line, cols))
		}
	}
	return lines
}

func result(c history.Command) string {
	if c.ExitCode == 0 {
		return "성공"
	}
	return fmt.Sprintf("실패(%d)", c.ExitCode)
}

func oneLine(text string) string {
	return strings.ReplaceAll(text, "\n", " ")
}
