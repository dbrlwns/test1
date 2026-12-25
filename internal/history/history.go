// Package history는 실행이 끝난 명령을 SQLite 파일에 저장하고 찾는다.
package history

import (
	"database/sql"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/text/unicode/norm"
)

// Command는 실행이 끝난 명령 하나의 기록이다.
type Command struct {
	ID        int64
	Text      string
	Directory string
	StartedAt time.Time
	ExitCode  int
	Output    string
}

// History는 명령 기록이 담긴 SQLite 파일이다.
type History struct {
	db *sql.DB
}

// Open은 dir 폴더의 기록 파일을 연다. 파일이 없으면 만든다.
func Open(dir string) (*History, error) {
	// WAL과 대기 시간: 이 프로그램을 여러 창에서 켜도 서로 기다렸다가 저장한다.
	db, err := sql.Open("sqlite3", filepath.Join(dir, "history.db")+"?_journal_mode=WAL&_busy_timeout=5000")
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS commands (
		id         INTEGER PRIMARY KEY,
		text       TEXT    NOT NULL, -- 입력한 명령
		directory  TEXT    NOT NULL, -- 실행한 폴더
		started_at INTEGER NOT NULL, -- 시작한 시각(유닉스 초)
		exit_code  INTEGER NOT NULL, -- 0이면 성공
		output     TEXT    NOT NULL
	)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &History{db}, nil
}

func (h *History) Save(c Command) error {
	_, err := h.db.Exec(
		`INSERT INTO commands (text, directory, started_at, exit_code, output) VALUES (?, ?, ?, ?, ?)`,
		Clean(c.Text), Clean(c.Directory), c.StartedAt.Unix(), c.ExitCode, Clean(c.Output))
	return err
}

// Find는 명령이나 출력에 word가 들어 있는 기록을 최근 것부터 찾는다. 출력은 Output으로 따로 읽는다.
func (h *History) Find(word string) ([]Command, error) {
	// LIKE에서 %와 _는 "아무 글자"라는 뜻이라, 글자 그대로 찾도록 바꾼다.
	pattern := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(Clean(word)) + "%"
	rows, err := h.db.Query(`SELECT id, text, directory, started_at, exit_code FROM commands
		WHERE text LIKE ? ESCAPE '\' OR output LIKE ? ESCAPE '\'
		ORDER BY id DESC LIMIT 200`, pattern, pattern)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var found []Command
	for rows.Next() {
		var c Command
		var startedAt int64
		if err := rows.Scan(&c.ID, &c.Text, &c.Directory, &startedAt, &c.ExitCode); err != nil {
			return nil, err
		}
		c.StartedAt = time.Unix(startedAt, 0)
		found = append(found, c)
	}
	return found, rows.Err()
}

func (h *History) Output(id int64) (output string, err error) {
	err = h.db.QueryRow(`SELECT output FROM commands WHERE id = ?`, id).Scan(&output)
	return output, err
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
