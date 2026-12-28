package server

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"

	"exgo/internal/history"
)

// search는 Ctrl+B / 로 여는 기록 검색 화면이다. 목록을 보여 주다가, 하나를 고르면 그 출력이나 대화를 보여 준다.
type search struct {
	history *history.History
	word    string
	found   []history.Entry
	chosen  int
	err     error

	reading bool   // 고른 기록을 읽는 중
	text    string // 읽고 있는 출력이나 대화
	asking  bool   // 고른 기록을 지울지 묻는 중
	size    int    // 묻는 동안, 고른 기록과 같은 세션에 든 기록의 수
	top     int    // 화면 맨 위에 보이는 줄. -1이면 찾는 말이 처음 나오는 곳으로 간다.
}

func newSearch(h *history.History) *search {
	s := &search{history: h}
	s.find()
	return s
}

func (s *search) find() {
	s.found, s.err = s.history.Find(s.word)
	if s.err != nil {
		s.err = fmt.Errorf("기록을 읽지 못했어요: %w", s.err)
	}
	s.chosen = 0
}

// key는 키 하나를 처리한다. 검색 화면을 닫아야 하면 true를 돌려준다.
func (s *search) key(key string) (closed bool) {
	if s.asking {
		s.answer(key)
		return false
	}
	step := 0
	switch key {
	case "\x04", "\x1b[3~": // Ctrl+D, Delete
		s.ask()
		return false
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
			s.text, s.err = s.read(s.found[s.chosen])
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

// ask는 고른 기록을 지울지 묻는다. 되돌릴 수 없어서 바로 지우지 않는다.
func (s *search) ask() {
	if len(s.found) == 0 {
		return
	}
	s.size = 0
	if id := session(s.found[s.chosen]); id != 0 {
		s.size, s.err = s.history.SessionSize(id)
	}
	s.asking = s.err == nil
}

// answer는 지울지 물었을 때 누른 키를 처리한다. 정해 둔 키가 아니면 지우지 않는다.
func (s *search) answer(key string) {
	s.asking = false
	e := s.found[s.chosen]
	var err error
	switch {
	case key == "\r":
		err = s.history.Delete(e)
	case (key == "a" || key == "A" || key == "ㅁ") && s.size > 1:
		err = s.history.DeleteSession(session(e))
	default:
		return
	}
	chosen := s.chosen
	s.find()
	s.chosen = max(min(chosen, len(s.found)-1), 0) // 지운 자리에 온 다음 기록을 고른다.
	s.reading = false
	if err != nil {
		s.err = fmt.Errorf("기록을 지우지 못했어요: %w", err)
	}
}

// read는 고른 기록에서 보여 줄 글을 만든다.
func (s *search) read(e history.Entry) (string, error) {
	if e.Turn != nil {
		answer, err := s.history.AnswerOf(e.Turn.ID)
		if e.Turn.AnsweredAt.IsZero() {
			answer = "(답변이 없어요. 아직 답하는 중이거나, 도중에 멈췄어요)"
		}
		return "❯ " + e.Turn.Question + "\n\n" + answer, err
	}
	output, err := s.history.Output(e.Command.ID)
	switch {
	case output != "":
	case e.Command.Running():
		output = "(아직 실행 중이에요. 출력은 끝난 뒤에 저장돼요)"
	default:
		output = "(화면에 남은 출력이 없어요)"
	}
	return output, err
}

// draw는 창을 가득 채우는 줄들과 커서가 놓일 열을 만든다. 커서는 항상 첫 줄에 있다.
func (s *search) draw(cols, rows int) (lines []string, cursor int) {
	title := " 기록 검색: " + s.word
	help := " ↑↓ 고르기 · Enter 내용 보기 · Ctrl+D 지우기 · Esc 닫기"
	var body []string
	if s.reading {
		e := s.found[s.chosen]
		title = fmt.Sprintf(" %s  %s   (%s)", result(e), summary(e), directory(e))
		help = " ↑↓ PageUp PageDown 넘기기 · Ctrl+D 지우기 · Esc 목록으로"
		body = s.drawOutput(cols, max(rows-2, 0))
	} else {
		body = s.drawList(cols, max(rows-2, 0))
	}

	if s.asking {
		help = " 지울까요? 되돌릴 수 없어요. Enter 지우기 · Esc 취소"
		if s.size > 1 {
			help = fmt.Sprintf(" 지울까요? 되돌릴 수 없어요. Enter 이것만 · A 이 칸 전체 %d개 · Esc 취소", s.size)
		}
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
		return []string{fit(" "+s.err.Error(), cols)}
	case len(s.found) == 0:
		return []string{fit(" 찾은 기록이 없어요", cols)}
	}
	first := max(s.chosen-rows+1, 0) // 고른 줄이 항상 보이게
	for i := first; i < min(first+rows, len(s.found)); i++ {
		e := s.found[i]
		line := fit(fmt.Sprintf(" %s  %s  %s", e.Time().Format("01/02 15:04"), fit(result(e), 9), summary(e)), cols)
		if i == s.chosen {
			line = "\x1b[7m" + line + ansi.ResetStyle
		} else if c := e.Command; c != nil && c.Exited && c.ExitCode != 0 {
			line = "\x1b[31m" + line + ansi.ResetStyle
		}
		lines = append(lines, line)
	}
	return lines
}

func (s *search) drawOutput(cols, rows int) (lines []string) {
	word := strings.ToLower(history.Clean(s.word))
	matches := func(line string) bool { return word != "" && strings.Contains(strings.ToLower(line), word) }

	all := strings.Split(ansi.Hardwrap(s.text, cols, true), "\n")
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

func result(e history.Entry) string {
	if e.Turn != nil {
		if e.Turn.AnsweredAt.IsZero() {
			return "답변 없음"
		}
		return "답변"
	}
	c := e.Command
	switch {
	case c.Running():
		return "실행 중"
	case !c.Exited:
		return "중단됨"
	case c.ExitCode == 0:
		return "성공"
	}
	return fmt.Sprintf("실패(%d)", c.ExitCode)
}

// summary는 기록 하나를 한 줄로 보여 준다. $는 명령이고 ✻는 Claude와 나눈 대화다.
func summary(e history.Entry) string {
	if e.Turn != nil {
		return "✻ " + oneLine(e.Turn.Question)
	}
	return "$ " + oneLine(e.Command.Text)
}

func session(e history.Entry) int64 {
	if e.Turn != nil {
		return e.Turn.SessionID
	}
	return e.Command.SessionID
}

func directory(e history.Entry) string {
	if e.Turn != nil {
		return e.Turn.Directory
	}
	return e.Command.Directory
}

func oneLine(text string) string {
	return strings.ReplaceAll(text, "\n", " ")
}
