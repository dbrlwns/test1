// Package history는 세션과 명령, Claude와 나눈 대화를 SQLite 파일에 저장하고 찾는다.
//
//	history.go  저장하고 찾기
//	schema.go   표의 구조와, 옛 파일을 새 구조로 바꾸기
package history

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/text/unicode/norm"
)

// Session은 칸 하나가 열려서 닫힐 때까지다.
type Session struct {
	ID        int64 // 저장하기 전에는 0
	Directory string
	StartedAt time.Time
	EndedAt   time.Time // 아직 열려 있으면 비어 있다
}

// Command는 실행한 명령 하나의 기록이다. 실행 중일 때 먼저 저장하고, 끝나면 나머지를 채운다.
//
//	실행 중        Exited가 false이고 EndedAt이 비어 있다
//	끝났다         Exited가 true이고 ExitCode가 있다
//	중단됐다       Exited가 false인데 EndedAt이 있다. 끝나기 전에 칸이 닫혔다
type Command struct {
	ID        int64 // 저장하기 전에는 0
	SessionID int64 // 세션을 구분하기 전에 저장한 기록이면 0
	Text      string
	Directory string
	StartedAt time.Time
	EndedAt   time.Time // 세션을 구분하기 전에 저장한 기록은 끝났어도 비어 있다
	Exited    bool
	ExitCode  int
	Output    string
}

// Running은 명령이 아직 실행 중인지 알려 준다.
func (c Command) Running() bool { return !c.Exited && c.EndedAt.IsZero() }

// Turn은 Claude에게 한 질문 하나와 그 답변이다. 질문할 때 먼저 저장하고, 답변이 끝나면 채운다.
type Turn struct {
	ID           int64
	SessionID    int64
	Conversation string // Claude가 정한 대화 번호
	Prompt       string // Claude가 정한 질문 번호
	Directory    string
	AskedAt      time.Time
	AnsweredAt   time.Time // 답하는 중이거나 중단됐으면 비어 있다. Claude가 중단을 알려 주지 않아서 둘을 구분할 수 없다.
	Question     string
	Answer       string
}

// Entry는 찾은 기록 하나다. 명령이거나 대화이고, 다른 하나는 nil이다.
type Entry struct {
	Command *Command
	Turn    *Turn
}

// Time은 명령을 시작했거나 질문한 시각이다.
func (e Entry) Time() time.Time {
	if e.Turn != nil {
		return e.Turn.AskedAt
	}
	return e.Command.StartedAt
}

// History는 명령과 대화의 기록이 담긴 SQLite 파일이다.
type History struct {
	db       *sql.DB
	path     string
	backup   string // 구조 0에서 바꿀 때 남긴 사본의 경로. 사본이 없을 수도 있다.
	NewTurns bool   // 이번에 처음으로 대화를 저장할 수 있게 됐다. 사용자에게 한 번 알려야 한다.
}

// Open은 dir 폴더의 기록 파일을 연다. 파일이 없으면 만들고, 옛 구조면 사본을 남긴 뒤 새 구조로 바꾼다.
func Open(dir string) (*History, error) {
	// WAL과 대기 시간: 이 프로그램을 여러 창에서 켜도 서로 기다렸다가 저장한다.
	path := filepath.Join(dir, "history.db")
	db, err := sql.Open("sqlite3", path+"?_journal_mode=WAL&_busy_timeout=5000&"+wipe)
	if err != nil {
		return nil, err
	}
	from, err := upgrade(db, dir)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("%w (%s)", err, path)
	}
	return &History{db: db, path: path, backup: filepath.Join(dir, backupName), NewTurns: from < 2}, nil
}

// Path는 기록 파일의 위치다.
func (h *History) Path() string { return h.path }

func (h *History) Close() error { return h.db.Close() }

// SaveSession은 세션을 저장한다. 처음이면 새로 만들어 ID를 채우고, 이미 저장한 것이면 고친다.
func (h *History) SaveSession(s *Session) error {
	if s.ID != 0 {
		_, err := h.db.Exec(`UPDATE sessions SET ended_at = ? WHERE id = ?`, seconds(s.EndedAt), s.ID)
		return err
	}
	return h.insert(&s.ID, `INSERT INTO sessions (directory, started_at, ended_at) VALUES (?, ?, ?)`,
		Clean(s.Directory), seconds(s.StartedAt), seconds(s.EndedAt))
}

// Save는 명령을 저장한다. 처음이면 새로 만들어 ID를 채우고, 이미 저장한 것이면 고친다.
func (h *History) Save(c *Command) error {
	exitCode := sql.NullInt64{Int64: int64(c.ExitCode), Valid: c.Exited}
	session := sql.NullInt64{Int64: c.SessionID, Valid: c.SessionID != 0}
	if c.ID != 0 {
		// 실행 중에 지운 명령이면 고칠 것이 없다. SQLite는 지운 번호를 다른 칸의 새 명령에 다시 쓸 수 있어서 세션도 견준다.
		_, err := h.db.Exec(`UPDATE commands SET ended_at = ?, exit_code = ?, output = ? WHERE id = ? AND session_id IS ?`,
			seconds(c.EndedAt), exitCode, Clean(c.Output), c.ID, session)
		return err
	}
	return h.insert(&c.ID, `INSERT INTO commands (session_id, text, directory, started_at, ended_at, exit_code, output)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		session, Clean(c.Text), Clean(c.Directory), seconds(c.StartedAt), seconds(c.EndedAt), exitCode, Clean(c.Output))
}

// Ask는 Claude에게 한 질문을 저장한다.
func (h *History) Ask(t *Turn) error {
	session := sql.NullInt64{Int64: t.SessionID, Valid: t.SessionID != 0}
	return h.insert(&t.ID, `INSERT INTO turns (session_id, conversation_id, prompt_id, directory, asked_at, answered_at, question, answer)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		session, t.Conversation, t.Prompt, Clean(t.Directory), seconds(t.AskedAt), seconds(t.AnsweredAt), Clean(t.Question), Clean(t.Answer))
}

// Answer는 대화 번호와 질문 번호가 같은 마지막 질문에 답변을 채운다. Claude가 답을 고쳐 다시 끝내면 새 답변으로 바꾼다.
// 질문의 기록이 없으면 답변도 저장하지 않는다. 시크릿 모드에서 물었거나, 그사이 사용자가 지운 질문이기 때문이다.
func (h *History) Answer(t *Turn) error {
	_, err := h.db.Exec(`UPDATE turns SET answered_at = ?, answer = ?
		WHERE id = (SELECT max(id) FROM turns WHERE conversation_id = ? AND prompt_id = ?)`,
		seconds(t.AnsweredAt), Clean(t.Answer), t.Conversation, t.Prompt)
	return err
}

func (h *History) insert(id *int64, query string, values ...any) error {
	result, err := h.db.Exec(query, values...)
	if err != nil {
		return err
	}
	*id, err = result.LastInsertId()
	return err
}

// wipe는 지운 내용이 있던 자리를 0으로 덮어쓰게 하는 설정이다. 이것이 없으면 지워도 파일 안에 글자가 남는다.
const wipe = "_secure_delete=on"

// Delete는 기록 하나를 지운다. 되돌릴 수 없다.
func (h *History) Delete(e Entry) error {
	if e.Turn != nil {
		return h.erase(e.Turn.ID, `DELETE FROM turns WHERE id = ?`)
	}
	if e.Command.SessionID == 0 {
		if err := h.deleteFromBackup(e.Command.ID); err != nil {
			return err
		}
	}
	return h.erase(e.Command.ID, `DELETE FROM commands WHERE id = ?`)
}

// DeleteSession은 한 칸에서 한 일을 모두 지운다. 칸이 아직 열려 있으면 앞으로 할 일을 적어야 하므로 세션 자체는 남긴다.
func (h *History) DeleteSession(id int64) error {
	return h.erase(id,
		`DELETE FROM commands WHERE session_id = ?`,
		`DELETE FROM turns WHERE session_id = ?`,
		`DELETE FROM sessions WHERE id = ? AND ended_at IS NOT NULL`)
}

// SessionSize는 세션에 든 기록의 수다.
func (h *History) SessionSize(id int64) (size int, err error) {
	err = h.db.QueryRow(`SELECT (SELECT count(*) FROM commands WHERE session_id = ?1) + (SELECT count(*) FROM turns WHERE session_id = ?1)`, id).Scan(&size)
	return size, err
}

// erase는 지우는 문장을 한꺼번에 실행하고, 지운 내용이 파일에 남지 않게 한다.
func (h *History) erase(id int64, statements ...string) error {
	tx, err := h.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, statement := range statements {
		if _, err := tx.Exec(statement, id); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	// 최근에 쓴 내용은 history.db-wal에도 들어 있다. 본 파일로 옮기고 비운다.
	var busy, inLog, moved int
	if err := h.db.QueryRow(`PRAGMA wal_checkpoint(TRUNCATE)`).Scan(&busy, &inLog, &moved); err != nil {
		return err
	}
	if busy != 0 {
		return errors.New("목록에서는 지웠지만 다른 프로그램이 기록 파일을 쓰고 있어서, 파일 안에 내용이 남아 있을 수 있어요")
	}
	return nil
}

// deleteFromBackup은 옛 기록을 지울 때 사본에서도 지운다. 구조를 바꿀 때 번호를 그대로 옮겼으므로 번호가 같다.
func (h *History) deleteFromBackup(id int64) error {
	if _, err := os.Stat(h.backup); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	db, err := sql.Open("sqlite3", h.backup+"?_busy_timeout=5000&"+wipe)
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.Exec(`DELETE FROM commands WHERE id = ?`, id)
	return err
}

// CloseLeftovers는 지난번에 끝을 적지 못한 세션과 명령을 닫는다. 서버가 갑자기 꺼지면 남는다.
// 열려 있는 칸이 하나도 없을 때, 곧 서버가 막 켜졌을 때만 부른다.
// 언제 끝났는지는 알 수 없으므로, 그 세션에서 마지막으로 확인한 시각을 적는다.
func (h *History) CloseLeftovers() (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("%w (%s)", err, h.path)
		}
	}()
	tx, err := h.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, query := range []string{
		`UPDATE sessions SET ended_at = max(started_at,
			coalesce((SELECT max(max(started_at, coalesce(ended_at, 0))) FROM commands WHERE session_id = sessions.id), 0),
			coalesce((SELECT max(max(asked_at, coalesce(answered_at, 0))) FROM turns WHERE session_id = sessions.id), 0))
			WHERE ended_at IS NULL`,
		`UPDATE commands SET ended_at = coalesce((SELECT ended_at FROM sessions WHERE id = session_id), started_at)
			WHERE ended_at IS NULL AND exit_code IS NULL`,
	} {
		if _, err := tx.Exec(query); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// seconds는 시각을 유닉스 초로 바꾼다. 비어 있으면 NULL로 저장한다.
func seconds(t time.Time) sql.NullInt64 {
	return sql.NullInt64{Int64: t.Unix(), Valid: !t.IsZero()}
}

func fromSeconds(n sql.NullInt64) time.Time {
	if !n.Valid {
		return time.Time{}
	}
	return time.Unix(n.Int64, 0)
}

const (
	findLimit    = 200
	sessionLimit = 2000 // 세션 하나를 볼 때는 흐름이 끊기지 않게 더 많이 보여 준다
)

// Kind는 어떤 기록을 찾을지 정한다.
type Kind int

const (
	All Kind = iota
	Commands
	Turns
)

// Query는 찾을 기록의 조건이다. 빈 값은 모든 기록이다.
type Query struct {
	Word    string // 명령, 출력, 질문, 답변 어디에든 들어 있으면 된다
	Kind    Kind
	Session int64 // 0이 아니면 이 세션의 기록만 찾는다
}

// Find는 조건에 맞는 기록을 최근 것부터 찾는다. 세션 하나만 볼 때는 한 일의 순서대로 돌려준다.
// 출력과 답변은 길 수 있어서 비워 두고, Output과 AnswerOf로 따로 읽는다.
func (h *History) Find(q Query) ([]Entry, error) {
	limit := findLimit
	if q.Session != 0 {
		limit = sessionLimit
	}
	var found []Entry
	if q.Kind != Commands {
		turns, err := h.findTurns(q, limit)
		if err != nil {
			return nil, err
		}
		found = turns
	}
	if q.Kind != Turns {
		commands, err := h.findCommands(q, limit)
		if err != nil {
			return nil, err
		}
		found = append(found, commands...)
	}
	// 시각이 같으면 대화를 앞에 둔다. claude 명령을 시작한 다음에 질문하기 때문이다.
	slices.SortStableFunc(found, func(a, b Entry) int { return b.Time().Compare(a.Time()) })
	found = found[:min(len(found), limit)]
	if q.Session != 0 {
		slices.Reverse(found)
	}
	return found, nil
}

// like는 word가 들어 있는지 견주는 LIKE의 모양을 만든다. LIKE에서 %와 _는 "아무 글자"라는 뜻이라, 글자 그대로 찾도록 바꾼다.
func like(word string) string {
	return "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(Clean(word)) + "%"
}

func (h *History) findCommands(q Query, limit int) (found []Entry, err error) {
	rows, err := h.db.Query(`SELECT id, coalesce(session_id, 0), text, directory, started_at, ended_at, exit_code FROM commands
		WHERE (?1 = 0 OR session_id = ?1) AND (text LIKE ?2 ESCAPE '\' OR output LIKE ?2 ESCAPE '\')
		ORDER BY id DESC LIMIT ?3`, q.Session, like(q.Word), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var c Command
		var startedAt, endedAt, exitCode sql.NullInt64
		if err := rows.Scan(&c.ID, &c.SessionID, &c.Text, &c.Directory, &startedAt, &endedAt, &exitCode); err != nil {
			return nil, err
		}
		c.StartedAt, c.EndedAt = fromSeconds(startedAt), fromSeconds(endedAt)
		c.Exited, c.ExitCode = exitCode.Valid, int(exitCode.Int64)
		found = append(found, Entry{Command: &c})
	}
	return found, rows.Err()
}

func (h *History) findTurns(q Query, limit int) (found []Entry, err error) {
	rows, err := h.db.Query(`SELECT id, coalesce(session_id, 0), conversation_id, prompt_id, directory, asked_at, answered_at, question FROM turns
		WHERE (?1 = 0 OR session_id = ?1) AND (question LIKE ?2 ESCAPE '\' OR answer LIKE ?2 ESCAPE '\')
		ORDER BY id DESC LIMIT ?3`, q.Session, like(q.Word), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var t Turn
		var askedAt, answeredAt sql.NullInt64
		if err := rows.Scan(&t.ID, &t.SessionID, &t.Conversation, &t.Prompt, &t.Directory, &askedAt, &answeredAt, &t.Question); err != nil {
			return nil, err
		}
		t.AskedAt, t.AnsweredAt = fromSeconds(askedAt), fromSeconds(answeredAt)
		found = append(found, Entry{Turn: &t})
	}
	return found, rows.Err()
}

// Summary는 세션 하나를 목록에서 알아볼 수 있게 간추린 것이다.
type Summary struct {
	Session
	Commands, Turns int    // 기록의 수
	Question        string // 처음 한 질문
	Command         string // 처음 실행한 명령
}

// Sessions는 word가 들어 있는 기록을 가진 세션을 최근 것부터 찾는다. 기록이 하나도 없는 세션은 뺀다.
func (h *History) Sessions(word string) (found []Summary, err error) {
	condition, values := `EXISTS (SELECT 1 FROM commands WHERE session_id = s.id) OR EXISTS (SELECT 1 FROM turns WHERE session_id = s.id)`, []any{findLimit}
	if word != "" {
		condition = `id IN (SELECT session_id FROM commands WHERE text LIKE ?2 ESCAPE '\' OR output LIKE ?2 ESCAPE '\'
			UNION SELECT session_id FROM turns WHERE question LIKE ?2 ESCAPE '\' OR answer LIKE ?2 ESCAPE '\')`
		values = append(values, like(word))
	}
	rows, err := h.db.Query(`SELECT id, directory, started_at, ended_at,
		(SELECT count(*) FROM commands WHERE session_id = s.id),
		(SELECT count(*) FROM turns WHERE session_id = s.id),
		coalesce((SELECT question FROM turns WHERE session_id = s.id ORDER BY id LIMIT 1), ''),
		coalesce((SELECT text FROM commands WHERE session_id = s.id ORDER BY id LIMIT 1), '')
		FROM sessions s WHERE `+condition+` ORDER BY started_at DESC, id DESC LIMIT ?1`, values...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var s Summary
		var startedAt, endedAt sql.NullInt64
		if err := rows.Scan(&s.ID, &s.Directory, &startedAt, &endedAt, &s.Commands, &s.Turns, &s.Question, &s.Command); err != nil {
			return nil, err
		}
		s.StartedAt, s.EndedAt = fromSeconds(startedAt), fromSeconds(endedAt)
		found = append(found, s)
	}
	return found, rows.Err()
}

// Bytes는 기록이 차지하는 크기다. 아직 본 파일로 옮기지 않은 내용과, 구조를 바꿀 때 남긴 사본도 더한다.
func (h *History) Bytes() (size int64) {
	for _, path := range []string{h.path, h.path + "-wal", h.backup} {
		if info, err := os.Stat(path); err == nil { // 뒤의 둘은 없을 수 있다
			size += info.Size()
		}
	}
	return size
}

// DirectoryOf는 Claude를 켠 폴더다. 대화 도중에 Claude가 폴더를 옮길 수 있어서, 남아 있는 첫 질문의 폴더를 본다.
func (h *History) DirectoryOf(conversation string) (directory string, err error) {
	err = h.db.QueryRow(`SELECT directory FROM turns WHERE conversation_id = ? ORDER BY id LIMIT 1`, conversation).Scan(&directory)
	return directory, err
}

func (h *History) Output(id int64) (output string, err error) {
	err = h.db.QueryRow(`SELECT output FROM commands WHERE id = ?`, id).Scan(&output)
	return output, err
}

func (h *History) AnswerOf(id int64) (answer string, err error) {
	err = h.db.QueryRow(`SELECT answer FROM turns WHERE id = ?`, id).Scan(&answer)
	return answer, err
}

// Clean은 저장하고 찾을 글자의 모양을 맞춘다. macOS 파일 이름은 "ㄷㅏㄴ"처럼 풀어 쓴 한글일 수
// 있어서, 합친 모양으로 바꿔야 키보드로 친 "단"으로 찾을 수 있다. 제어 문자는 없앤다.
func Clean(text string) string {
	return norm.NFC.String(strings.Map(func(r rune) rune {
		switch {
		case r == '\n':
			return r
		case r == '\t':
			return ' '
		case unicode.IsControl(r):
			return -1
		}
		return r
	}, strings.ToValidUTF8(text, "?")))
}
