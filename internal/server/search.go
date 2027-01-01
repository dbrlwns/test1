package server

import (
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"

	"ttyl/internal/history"
)

// view는 목록에 무엇을 보여 줄지다. Tab을 누르면 다음 것으로 바뀐다.
type view int

const (
	viewAll view = iota
	viewCommands
	viewTurns
	viewSessions
	viewCount
)

func (v view) String() string { return [...]string{"전체", "명령만", "대화만", "세션별"}[v] }

// brokenGuide는 기록 파일에 문제가 있을 때 사용자가 할 수 있는 일이다.
const brokenGuide = "파일이 망가졌다면, 기록 폴더에서 이름이 history.db로 시작하는 파일을 모두 다른 곳으로 옮긴 다음 " +
	"칸을 모두 닫고 ttyl을 다시 켜세요. 새 기록 파일로 시작해요. 지금 있는 파일은 ttyl이 지우거나 고치지 않아요."

// search는 Ctrl+B / 로 여는 기록 검색 화면이다. 목록을 보여 주다가, 하나를 고르면 그 출력이나 대화를 보여 준다.
type search struct {
	history     *history.History // 기록 파일을 열지 못했으면 nil이고, 이유가 unavailable에 있다
	unavailable error
	problem     string // 검색 화면을 열 때 저장이 안 되고 있었으면 그 이유
	view        view
	word        string
	found       []history.Entry   // 찾은 기록
	sessions    []history.Summary // 찾은 세션. viewSessions일 때만 쓴다.
	chosen      int               // 목록에서 고른 줄
	bytes       int64             // 기록 파일의 크기
	message     string            // 다음 키를 누를 때까지 맨 아랫줄에 보여 줄 말
	err         error

	session int64   // 0이 아니면 이 세션의 기록만 보는 중
	outer   *search // 세션으로 들어오기 전의 화면. Esc를 누르면 돌아간다.

	reading bool   // 고른 기록을 읽는 중
	text    string // 읽고 있는 출력이나 대화
	asking  bool   // 고른 기록을 지울지 묻는 중
	size    int    // 묻는 동안, 고른 기록과 같은 세션에 든 기록의 수
	top     int    // 화면 맨 위에 보이는 줄. -1이면 찾는 말이 처음 나오는 곳으로 간다.

	// 아래 둘은 검색 화면 밖에서 할 일이다. key가 적어 두면 app의 coverKey가 꺼내서 한다.
	copying string         // 복사할 글
	again   *history.Entry // 칸에서 이어서 할 기록
}

func newSearch(h *history.History, unavailable error, problem string) *search {
	s := &search{history: h, unavailable: unavailable, problem: problem}
	s.find()
	return s
}

// find는 기록을 다시 찾고, 맨 윗줄을 고른다.
func (s *search) find() {
	s.found, s.sessions, s.chosen, s.err = nil, nil, 0, nil
	if s.history == nil {
		s.err = fmt.Errorf("기록 파일을 열지 못해서 기록하지 않고 있어요. 셸과 Claude는 평소처럼 쓸 수 있어요.\n\n이유: %w\n\n%s", s.unavailable, brokenGuide)
		return
	}
	if s.view == viewSessions {
		s.sessions, s.err = s.history.Sessions(s.word)
	} else {
		kind := map[view]history.Kind{viewAll: history.All, viewCommands: history.Commands, viewTurns: history.Turns}[s.view]
		s.found, s.err = s.history.Find(history.Query{Word: s.word, Kind: kind, Session: s.session})
	}
	if s.err != nil {
		s.err = fmt.Errorf("기록을 읽지 못했어요: %w (%s)\n\n%s", s.err, s.history.Path(), brokenGuide)
	}
	s.bytes = s.history.Bytes()
}

// refresh는 기록을 지운 뒤에 다시 찾는다. 지운 자리에 온 다음 기록을 고른다.
func (s *search) refresh() {
	chosen := s.chosen
	s.find()
	s.choose(chosen)
}

func (s *search) choose(i int) {
	s.chosen = max(min(i, s.count()-1), 0)
}

// count는 목록의 줄 수다. 찾은 기록과 찾은 세션 중 하나는 늘 비어 있다.
func (s *search) count() int { return len(s.found) + len(s.sessions) }

// nextView는 Tab을 눌렀을 때 바뀔 화면이다. 세션 안에서는 세션 목록을 건너뛴다.
func (s *search) nextView() view {
	next := (s.view + 1) % viewCount
	if next == viewSessions && s.session != 0 {
		next = viewAll
	}
	return next
}

// key는 키 하나를 처리한다. 검색 화면을 닫아야 하면 true를 돌려준다.
func (s *search) key(key string) (closed bool) {
	s.message = ""
	if s.asking {
		s.answer(key)
		return false
	}
	switch key {
	case "\x04", "\x1b[3~": // Ctrl+D, Delete
		s.ask()
		return false
	case "\x13": // Ctrl+S
		s.enterSession()
		return false
	case "\x12": // Ctrl+R
		if e := s.entry(); e != nil {
			s.again = e
		}
		return false
	case "\x19": // Ctrl+Y
		if e := s.entry(); e != nil {
			s.copying, s.err = s.content(*e)
			if s.err == nil && s.copying == "" {
				s.message = "복사할 글이 없어요."
			}
		}
		return false
	case "\x1b", "\x03": // Esc, Ctrl+C
		switch {
		case s.reading:
			s.reading = false
		case s.outer != nil:
			*s = *s.outer
			s.refresh() // 세션 안에서 지운 기록이 있을 수 있다
		default:
			return true
		}
		return false
	}
	step := vertical(key)
	if s.reading {
		s.top = max(s.top+step, 0)
		return false
	}

	switch {
	case step != 0:
		s.choose(s.chosen + step)
	case key == "\t":
		s.view = s.nextView()
		s.find()
	case key == "\r":
		switch {
		case s.count() == 0:
		case s.view == viewSessions:
			s.enterSession()
		default:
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

// entry는 고른 기록이다. 목록이 비었거나 세션을 고르는 중이면 이유를 알리고 nil을 돌려준다.
func (s *search) entry() *history.Entry {
	if len(s.found) == 0 {
		if len(s.sessions) > 0 {
			s.message = "Enter로 세션에 들어가서, 명령이나 대화를 고른 다음 누르세요."
		}
		return nil
	}
	return &s.found[s.chosen]
}

// chosenSession은 고른 줄이 속한 세션이다. 세션을 구분하기 전의 기록이면 0이다.
func (s *search) chosenSession() int64 {
	if s.view == viewSessions {
		return s.sessions[s.chosen].ID
	}
	return session(s.found[s.chosen])
}

// enterSession은 고른 줄이 속한 세션으로 들어가, 그 칸에서 한 일을 순서대로 보여 준다.
// 기록에서 들어왔으면 앞뒤를 바로 볼 수 있게 그 기록을 고른 채로 둔다. 찾던 말은 비운다. 그래야 앞뒤가 빠지지 않는다.
func (s *search) enterSession() {
	if s.count() == 0 || s.session != 0 {
		return
	}
	id := s.chosenSession()
	if id == 0 {
		s.message = "세션을 구분하기 전에 저장한 기록이라, 어느 칸에서 했는지 알 수 없어요."
		return
	}
	outer := *s
	outer.reading = false
	*s = search{history: s.history, problem: s.problem, session: id, outer: &outer}
	s.find()
	if outer.view != viewSessions {
		from := outer.found[outer.chosen]
		s.choose(slices.IndexFunc(s.found, func(e history.Entry) bool { return same(e, from) }))
	}
}

func same(a, b history.Entry) bool {
	if a.Turn != nil && b.Turn != nil {
		return a.Turn.ID == b.Turn.ID
	}
	return a.Command != nil && b.Command != nil && a.Command.ID == b.Command.ID
}

// ask는 고른 기록을 지울지 묻는다. 되돌릴 수 없어서 바로 지우지 않는다.
func (s *search) ask() {
	if s.count() == 0 {
		return
	}
	s.size = 0
	if id := s.chosenSession(); id != 0 {
		s.size, s.err = s.history.SessionSize(id)
	}
	s.asking = s.err == nil
}

// answer는 지울지 물었을 때 누른 키를 처리한다. 정해 둔 키가 아니면 지우지 않는다.
func (s *search) answer(key string) {
	s.asking = false
	all := key == "a" || key == "A" || key == "ㅁ"
	var err error
	switch {
	case s.view == viewSessions && key == "\r", s.view != viewSessions && all && s.size > 1:
		err = s.history.DeleteSession(s.chosenSession())
	case s.view != viewSessions && key == "\r":
		err = s.history.Delete(s.found[s.chosen])
	default:
		return
	}
	s.refresh()
	s.reading = false
	if err != nil {
		s.err = fmt.Errorf("기록을 지우지 못했어요: %w", err)
	}
}

// content는 기록에 저장된 출력이나 답변이다.
func (s *search) content(e history.Entry) (string, error) {
	if e.Turn != nil {
		return s.history.AnswerOf(e.Turn.ID)
	}
	return s.history.Output(e.Command.ID)
}

// read는 고른 기록에서 보여 줄 글을 만든다.
func (s *search) read(e history.Entry) (string, error) {
	output, err := s.content(e)
	if e.Turn != nil {
		answer := output
		if e.Turn.AnsweredAt.IsZero() {
			answer = "(답변이 없어요. 아직 답하는 중이거나, 도중에 멈췄어요)"
		}
		return "❯ " + e.Turn.Question + "\n\n" + answer, err
	}
	switch {
	case output != "":
	case !savesOutput:
		c := e.Command
		output = fmt.Sprintf("폴더  %s\n시작  %s", c.Directory, c.StartedAt.Format("2006-01-02 15:04:05"))
		if !c.EndedAt.IsZero() {
			output += "\n끝    " + c.EndedAt.Format("2006-01-02 15:04:05")
		}
	case e.Command.Running():
		output = "(아직 실행 중이에요. 출력은 끝난 뒤에 저장돼요)"
	default:
		output = "(화면에 남은 출력이 없어요)"
	}
	return output, err
}

// draw는 창을 가득 채우는 줄들과 커서가 놓일 열을 만든다. 커서는 항상 첫 줄에 있다.
func (s *search) draw(cols, rows int) (lines []string, cursor int) {
	var title, corner string
	var body []string
	if s.reading {
		e := s.found[s.chosen]
		title = fmt.Sprintf(" %s  %s   (%s)", result(e), summary(e), directory(e))
		body = s.drawOutput(cols, max(rows-2, 0))
	} else {
		title = fmt.Sprintf(" 기록 검색(%s): %s", s.view, s.word)
		if s.session != 0 {
			title = fmt.Sprintf(" 이 세션에서 검색(%s): %s", s.view, s.word)
		}
		if s.history != nil {
			corner = "기록 파일 " + size(s.bytes) + " "
		}
		body = s.drawList(cols, max(rows-2, 0))
		if s.problem != "" && s.err == nil { // 저장은 안 돼도 지난 기록은 볼 수 있으니, 목록 위에 함께 보여 준다
			body = wrap("⚠ 지금 하는 일이 저장되지 않고 있어요.\n\n이유: "+s.problem+"\n\n"+brokenGuide+"\n\n", cols, max(rows-2, 0))
			body = append(body, s.drawList(cols, max(rows-2-len(body), 0))...)
		}
	}
	cursor = min(ansi.StringWidth(title), cols-1)
	if gap := cols - ansi.StringWidth(title) - ansi.StringWidth(corner); gap > 1 { // 자리가 없으면 찾는 말을 먼저 보여 준다
		title += strings.Repeat(" ", gap) + corner
	}

	lines = append(lines, "\x1b[1m"+fit(title, cols)+ansi.ResetStyle)
	lines = append(lines, body...)
	for len(lines) < rows-1 {
		lines = append(lines, fit("", cols))
	}
	lines = append(lines, "\x1b[7m"+fit(" "+s.help(), cols)+ansi.ResetStyle)
	return lines, cursor
}

// help는 맨 아랫줄에 보여 줄, 지금 누를 수 있는 키다.
func (s *search) help() string {
	switch {
	case s.message != "":
		return s.message
	case s.history == nil:
		return "Esc 닫기"
	case s.asking && s.view == viewSessions:
		return fmt.Sprintf("이 세션의 기록 %d개를 지울까요? 되돌릴 수 없어요. Enter 지우기 · Esc 취소", s.size)
	case s.asking && s.size > 1:
		return fmt.Sprintf("지울까요? 되돌릴 수 없어요. Enter 이것만 · A 이 칸 전체 %d개 · Esc 취소", s.size)
	case s.asking:
		return "지울까요? 되돌릴 수 없어요. Enter 지우기 · Esc 취소"
	case s.view == viewSessions:
		return fmt.Sprintf("↑↓ 고르기 · Enter 보기 · Tab %s · Ctrl+D 지우기 · Esc 닫기", s.nextView())
	case s.count() == 0 && s.session != 0:
		return fmt.Sprintf("Tab %s · Esc 돌아가기", s.nextView())
	case s.count() == 0:
		return fmt.Sprintf("Tab %s · Esc 닫기", s.nextView())
	}
	again := "R 다시 쓰기"
	if s.found[s.chosen].Turn != nil {
		again = "R 대화 잇기"
	}
	if s.session == 0 {
		again += " S 세션"
	}
	keys := "Ctrl+ " + again + " Y 복사 D 지우기"
	if s.reading {
		return "↑↓ 넘기기 · " + keys + " · Esc 목록으로"
	}
	return fmt.Sprintf("Enter 보기 · Tab %s · %s · Esc 뒤로", s.nextView(), keys)
}

// wrap은 글을 창 너비에 맞게 여러 줄로 나눈다. rows줄을 넘으면 뒤를 자른다.
func wrap(text string, cols, rows int) (lines []string) {
	for _, line := range strings.Split(ansi.Wrap(text, max(cols-2, 1), ""), "\n") {
		lines = append(lines, fit(" "+line, cols))
	}
	return lines[:min(len(lines), rows)]
}

func (s *search) drawList(cols, rows int) (lines []string) {
	switch {
	case s.err != nil:
		return wrap(s.err.Error(), cols, rows)
	case s.count() == 0:
		return []string{fit(" 찾은 기록이 없어요", cols)}
	}
	first := max(s.chosen-rows+1, 0) // 고른 줄이 항상 보이게
	for i := first; i < min(first+rows, s.count()); i++ {
		text, failed := "", false
		if s.view == viewSessions {
			text = sessionLine(s.sessions[i])
		} else {
			e := s.found[i]
			text = fmt.Sprintf(" %s  %s  %s", e.Time().Format(timeFormat), fit(result(e), 9), summary(e))
			failed = e.Command != nil && e.Command.Exited && e.Command.ExitCode != 0
		}
		line := fit(text, cols)
		if i == s.chosen {
			line = "\x1b[7m" + line + ansi.ResetStyle
		} else if failed {
			line = "\x1b[31m" + line + ansi.ResetStyle
		}
		lines = append(lines, line)
	}
	return lines
}

const timeFormat = "01/02 15:04"

// sessionLine은 세션 하나를 한 줄로 보여 준다. 번호만으로는 무엇을 했는지 알 수 없어서, 처음 한 질문을 보여 준다.
// Claude를 쓰지 않은 세션이면 처음 실행한 명령을 보여 준다.
func sessionLine(s history.Summary) string {
	first := "$ " + s.Command
	if s.Question != "" {
		first = "✻ " + s.Question
	}
	return fmt.Sprintf(" %s  %s  %s %s %s", s.StartedAt.Format(timeFormat), fit(filepath.Base(s.Directory), 12),
		fit(fmt.Sprintf("명령 %d", s.Commands), 9), fit(fmt.Sprintf("대화 %d", s.Turns), 9), oneLine(first))
}

// size는 파일 크기를 읽기 쉬운 단위로 바꾼다.
func size(bytes int64) string {
	switch {
	case bytes < 1000*1000:
		return fmt.Sprintf("%dKB", (bytes+999)/1000)
	case bytes < 1000*1000*1000:
		return fmt.Sprintf("%.1fMB", float64(bytes)/1e6)
	}
	return fmt.Sprintf("%.1fGB", float64(bytes)/1e9)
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

// savesOutput은 명령의 출력과 종료 코드도 저장하는지 알려 준다. 윈도우에서는 입력한 명령만 저장하므로, 성공했는지 알 수 없다.
const savesOutput = runtime.GOOS != "windows"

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
	case !c.Exited && !savesOutput:
		return "끝남"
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
