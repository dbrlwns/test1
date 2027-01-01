package history

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// version은 지금 구조의 번호다. SQLite 파일의 user_version에 적어 둔다.
//
//	0  세션이 없던 때. 번호를 적지 않아서 0이다
//	1  세션이 생기고, 명령을 시작할 때부터 저장한다
//	2  Claude와 나눈 대화를 저장한다
//	3  세션별로 빨리 모아 본다
const version = 3

// backupName은 구조 0에서 바꾸기 전에 남기는 사본의 이름이다.
const backupName = "history-v0.db"

// 이미 만들어진 파일과 어긋나지 않도록, 아래 구조는 고치지 않고 다음 번호를 더한다.
const schema1 = `
CREATE TABLE sessions (
	id         INTEGER PRIMARY KEY,
	directory  TEXT    NOT NULL, -- 칸이 열린 폴더
	started_at INTEGER NOT NULL, -- 시각은 모두 유닉스 초
	ended_at   INTEGER           -- 열려 있으면 NULL
);
CREATE TABLE commands (
	id         INTEGER PRIMARY KEY,
	session_id INTEGER REFERENCES sessions (id), -- 구조 0에서 온 기록은 NULL
	text       TEXT    NOT NULL, -- 입력한 명령
	directory  TEXT    NOT NULL, -- 실행한 폴더
	started_at INTEGER NOT NULL,
	ended_at   INTEGER,          -- 실행 중이거나 구조 0에서 온 기록은 NULL
	exit_code  INTEGER,          -- 0이면 성공. 실행 중이거나 중단됐으면 NULL
	output     TEXT    NOT NULL
);`

const schema2 = `
CREATE TABLE turns (
	id              INTEGER PRIMARY KEY,
	session_id      INTEGER REFERENCES sessions (id),
	conversation_id TEXT    NOT NULL, -- Claude가 정한 대화 번호. 이어 간 대화는 번호가 같다
	prompt_id       TEXT    NOT NULL, -- Claude가 정한 질문 번호. 답변의 짝을 찾는 데 쓴다
	directory       TEXT    NOT NULL,
	asked_at        INTEGER NOT NULL,
	answered_at     INTEGER,          -- 답하는 중이거나 중단됐으면 NULL
	question        TEXT    NOT NULL,
	answer          TEXT    NOT NULL
);`

// 색인이 없으면 세션 하나를 볼 때마다 기록 전체를 훑는다.
const schema3 = `
CREATE INDEX commands_session ON commands (session_id);
CREATE INDEX turns_session ON turns (session_id);`

// upgrade는 기록 파일을 지금 구조로 맞추고, 원래 몇 번 구조였는지 알려 준다. 새 파일이면 0이다.
// 실패하면 파일은 원래 모습 그대로 남는다.
func upgrade(db *sql.DB, dir string) (from int, err error) {
	if err := db.QueryRow(`PRAGMA user_version`).Scan(&from); err != nil {
		return 0, err
	}
	switch {
	case from == version:
		return from, nil
	case from > version:
		return from, errors.New("더 새로운 ttyl이 만든 기록이에요. ttyl을 새 버전으로 바꿔 주세요")
	}

	var steps []string
	if from < 1 {
		steps, err = toSchema1(db, dir)
		if err != nil {
			return from, err
		}
	}
	if from < 2 {
		steps = append(steps, schema2)
	}
	steps = append(steps, schema3, fmt.Sprintf(`PRAGMA user_version = %d`, version))

	tx, err := db.Begin()
	if err != nil {
		return from, err
	}
	defer tx.Rollback() // 끝까지 가지 못하면 전부 없던 일이 된다
	for _, step := range steps {
		if _, err := tx.Exec(step); err != nil {
			return from, fmt.Errorf("기록을 새 구조로 바꾸지 못했어요: %w", err)
		}
	}
	return from, tx.Commit()
}

// toSchema1은 새 파일이나 구조 0인 파일을 구조 1로 만드는 순서다. 표를 새로 만들어 옮기는 일이라, 먼저 사본을 남긴다.
func toSchema1(db *sql.DB, dir string) (steps []string, err error) {
	var old bool
	if err := db.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = 'commands'`).Scan(&old); err != nil {
		return nil, err
	}
	if !old {
		return []string{schema1}, nil
	}
	if err := backup(db, filepath.Join(dir, backupName)); err != nil {
		return nil, fmt.Errorf("옛 기록의 사본을 만들지 못했어요: %w", err)
	}
	return []string{
		`ALTER TABLE commands RENAME TO old_commands`,
		schema1,
		`INSERT INTO commands (id, text, directory, started_at, exit_code, output)
			SELECT id, text, directory, started_at, exit_code, output FROM old_commands`,
		`DROP TABLE old_commands`,
	}, nil
}

// backup은 기록 전체를 path에 복사한다. 다 만든 다음에 이름을 붙여서, 만들다 만 사본이 남지 않게 한다.
func backup(db *sql.DB, path string) error {
	unfinished := path + ".new"
	if err := os.Remove(unfinished); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if _, err := db.Exec(`VACUUM INTO ?`, unfinished); err != nil {
		return err
	}
	return os.Rename(unfinished, path)
}
