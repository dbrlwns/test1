package history

import (
	"database/sql"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// oldFile은 세션이 없던 때(구조 0)의 기록 파일을 만든다. 표의 구조는 그때 코드에서 그대로 옮겼다.
func oldFile(t *testing.T, extra string) (dir string) {
	t.Helper()
	dir = t.TempDir()
	db := openFile(t, filepath.Join(dir, "history.db"))
	defer db.Close()
	_, err := db.Exec(`CREATE TABLE commands (
		id         INTEGER PRIMARY KEY,
		text       TEXT    NOT NULL, -- 입력한 명령
		directory  TEXT    NOT NULL, -- 실행한 폴더
		started_at INTEGER NOT NULL, -- 시작한 시각(유닉스 초)
		exit_code  INTEGER NOT NULL, -- 0이면 성공
		output     TEXT    NOT NULL
	);
	INSERT INTO commands VALUES (3, 'ls', '/a', 100, 0, '배포.txt'), (7, 'false', '/b', 200, 1, '');` + extra)
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func openFile(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func open(t *testing.T, dir string) *History {
	t.Helper()
	h, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Close() })
	return h
}

// find는 찾은 기록 중에서 명령만 돌려준다.
func find(t *testing.T, h *History, word string) (commands []Command) {
	t.Helper()
	found, err := h.Find(Query{Word: word})
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range found {
		if e.Command != nil {
			commands = append(commands, *e.Command)
		}
	}
	return commands
}

func TestUpgradeKeepsOldRecords(t *testing.T) {
	dir := oldFile(t, "")
	h := open(t, dir)
	if err := h.CloseLeftovers(); err != nil { // 서버가 켜질 때처럼
		t.Fatal(err)
	}

	found := find(t, h, "")
	if len(found) != 2 {
		t.Fatalf("옛 기록이 %d개, 기대한 값 2개", len(found))
	}
	failed, ok := found[0], found[1]
	if failed.ID != 7 || failed.Text != "false" || failed.Directory != "/b" || failed.StartedAt.Unix() != 200 || !failed.Exited || failed.ExitCode != 1 {
		t.Errorf("실패한 명령이 달라졌다: %+v", failed)
	}
	if ok.ID != 3 || !ok.Exited || ok.ExitCode != 0 || ok.SessionID != 0 {
		t.Errorf("성공한 명령이 달라졌다: %+v", ok)
	}
	if found := find(t, h, "배포"); len(found) != 1 || found[0].ID != 3 {
		t.Errorf("옛 출력을 찾지 못했다: %+v", found)
	}

	copied := openFile(t, filepath.Join(dir, "history-v0.db"))
	defer copied.Close()
	var count int
	if err := copied.QueryRow(`SELECT count(*) FROM commands`).Scan(&count); err != nil || count != 2 {
		t.Errorf("사본의 기록이 %d개(오류 %v), 기대한 값 2개", count, err)
	}

	open(t, dir) // 이미 바꾼 파일을 다시 열어도 탈이 없어야 한다
	if got := len(find(t, h, "")); got != 2 {
		t.Errorf("다시 연 뒤의 기록이 %d개, 기대한 값 2개", got)
	}
}

// 바꾸다가 실패하면 옛 기록이 그대로 남아야 한다. 이름이 같은 표를 미리 만들어 실패하게 한다.
func TestFailedUpgradeChangesNothing(t *testing.T) {
	dir := oldFile(t, `CREATE TABLE sessions (x);`)
	if h, err := Open(dir); err == nil {
		h.Close()
		t.Fatal("실패해야 한다")
	}
	db := openFile(t, filepath.Join(dir, "history.db"))
	defer db.Close()
	var count, version int
	if err := db.QueryRow(`SELECT count(*), (SELECT user_version FROM pragma_user_version) FROM commands`).Scan(&count, &version); err != nil {
		t.Fatal(err)
	}
	if count != 2 || version != 0 {
		t.Errorf("기록 %d개에 구조 %d, 기대한 값은 2개에 0", count, version)
	}
}

func TestNewerFileIsRefused(t *testing.T) {
	dir := t.TempDir()
	db := openFile(t, filepath.Join(dir, "history.db"))
	if _, err := db.Exec(`PRAGMA user_version = 99`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	if h, err := Open(dir); err == nil {
		h.Close()
		t.Error("모르는 구조의 파일은 열지 않아야 한다")
	}
}

func TestNewFileNeedsNoCopy(t *testing.T) {
	dir := t.TempDir()
	open(t, dir)
	if _, err := os.Stat(filepath.Join(dir, "history-v0.db")); err == nil {
		t.Error("옛 기록이 없으면 사본도 없어야 한다")
	}
}

// 서버가 갑자기 꺼지면 세션과 명령의 끝이 비어 있다. 다음에 켰을 때 실행 중으로 보이면 안 된다.
func TestCloseLeftovers(t *testing.T) {
	h := open(t, t.TempDir())
	session := &Session{Directory: "/a", StartedAt: time.Unix(100, 0)}
	if err := h.SaveSession(session); err != nil {
		t.Fatal(err)
	}
	done := &Command{SessionID: session.ID, Text: "done", StartedAt: time.Unix(110, 0), EndedAt: time.Unix(150, 0), Exited: true}
	left := &Command{SessionID: session.ID, Text: "left", StartedAt: time.Unix(140, 0)}
	for _, c := range []*Command{done, left} {
		if err := h.Save(c); err != nil {
			t.Fatal(err)
		}
	}
	if err := h.CloseLeftovers(); err != nil {
		t.Fatal(err)
	}

	var ended int64
	if err := h.db.QueryRow(`SELECT ended_at FROM sessions`).Scan(&ended); err != nil || ended != 150 {
		t.Errorf("세션이 끝난 시각 %d(오류 %v), 기대한 값은 마지막으로 확인한 150", ended, err)
	}
	if c := find(t, h, "left")[0]; c.Running() || c.Exited || c.EndedAt.Unix() != 150 {
		t.Errorf("끝을 모르는 명령은 150에 중단된 것으로 보여야 한다: %+v", c)
	}
	if c := find(t, h, "done")[0]; !c.Exited || c.EndedAt.Unix() != 150 {
		t.Errorf("이미 끝난 명령은 그대로여야 한다: %+v", c)
	}
}

// 구조 1에서 온 파일에도 대화를 저장할 수 있어야 하고, 처음이라는 것을 한 번만 알려야 한다.
func TestUpgradeFromSchema1(t *testing.T) {
	dir := t.TempDir()
	db := openFile(t, filepath.Join(dir, "history.db"))
	if _, err := db.Exec(schema1 + `PRAGMA user_version = 1;
		INSERT INTO sessions VALUES (1, '/a', 100, 200);
		INSERT INTO commands VALUES (1, 1, 'ls', '/a', 100, 101, 0, 'x');`); err != nil {
		t.Fatal(err)
	}
	db.Close()

	h := open(t, dir)
	if c := find(t, h, "ls"); len(c) != 1 || c[0].SessionID != 1 {
		t.Errorf("구조 1의 기록이 달라졌다: %+v", c)
	}
	if err := h.Ask(&Turn{Question: "질문", AskedAt: time.Now()}); err != nil {
		t.Error(err)
	}
	if !h.NewTurns || open(t, dir).NewTurns {
		t.Error("대화를 저장할 수 있게 된 첫 번에만 알려야 한다")
	}
}

func TestTurns(t *testing.T) {
	h := open(t, t.TempDir())
	at := func(seconds int64) time.Time { return time.Unix(seconds, 0) }
	if err := h.Save(&Command{Text: "claude", StartedAt: at(100)}); err != nil {
		t.Fatal(err)
	}
	for _, turn := range []*Turn{
		{Conversation: "a", Prompt: "1", Question: "첫째", AskedAt: at(100)},
		{Conversation: "a", Prompt: "2", Question: "둘째", AskedAt: at(200)},
		{Conversation: "b", Prompt: "2", Question: "다른 대화", AskedAt: at(300)},
	} {
		if err := h.Ask(turn); err != nil {
			t.Fatal(err)
		}
	}
	for _, answer := range []string{"처음 답", "고친 답"} {
		if err := h.Answer(&Turn{Conversation: "a", Prompt: "2", Answer: answer, AnsweredAt: at(250)}); err != nil {
			t.Fatal(err)
		}
	}
	if err := h.Answer(&Turn{Conversation: "c", Prompt: "9", Answer: "저장하면 안 되는 답", AnsweredAt: at(400)}); err != nil {
		t.Fatal(err)
	}

	found, err := h.Find(Query{Word: ""})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range found {
		if e.Command != nil {
			got = append(got, "$ "+e.Command.Text)
			continue
		}
		answer, err := h.AnswerOf(e.Turn.ID)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, e.Turn.Question+"/"+answer)
	}
	want := []string{"다른 대화/", "둘째/고친 답", "첫째/", "$ claude"}
	if !slices.Equal(got, want) {
		t.Errorf("찾은 기록이 %q, 기대한 값 %q", got, want)
	}
}

// leftover는 dir의 기록 파일들 중에 text가 남아 있는 파일을 찾는다.
func leftover(t *testing.T, dir, text string) (files []string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		content, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(content), text) {
			files = append(files, entry.Name())
		}
	}
	return files
}

func TestDirectoryOf(t *testing.T) {
	h := open(t, t.TempDir())
	for i, directory := range []string{"/work", "/work/inside"} { // 대화 도중에 Claude가 폴더를 옮겼다
		if err := h.Ask(&Turn{Conversation: "talk", Prompt: string(rune('1' + i)), Directory: directory, AskedAt: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := h.DirectoryOf("talk"); err != nil || got != "/work" {
		t.Errorf("대화를 시작한 폴더가 %q(오류 %v)", got, err)
	}
	if _, err := h.DirectoryOf("없는 대화"); err == nil {
		t.Error("없는 대화면 오류를 돌려줘야 한다")
	}
}

// 지운 내용은 목록뿐 아니라 파일 안에서도 사라져야 한다. 옛 구조에서 바꿀 때 남긴 사본에서도 마찬가지다.
func TestDeleteLeavesNothing(t *testing.T) {
	dir := oldFile(t, `INSERT INTO commands VALUES (8, 'old', '/a', 300, 0, 'OLD-PASSWORD');`)
	h := open(t, dir)
	at := time.Unix(400, 0)
	if err := h.Save(&Command{Text: "new", StartedAt: at, Output: strings.Repeat("NEW-PASSWORD ", 2000)}); err != nil {
		t.Fatal(err)
	}
	if err := h.Ask(&Turn{Conversation: "a", Prompt: "1", Question: "ASK-PASSWORD", AskedAt: at}); err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"OLD-PASSWORD", "NEW-PASSWORD", "ASK-PASSWORD"} {
		found, err := h.Find(Query{Word: secret})
		if err != nil || len(found) != 1 {
			t.Fatalf("%s: 찾은 기록 %d개(오류 %v)", secret, len(found), err)
		}
		if len(leftover(t, dir, secret)) == 0 {
			t.Fatalf("%s: 지우기 전에는 파일에 있어야 한다", secret)
		}
		if err := h.Delete(found[0]); err != nil {
			t.Fatal(err)
		}
		if files := leftover(t, dir, secret); len(files) > 0 {
			t.Errorf("%s: 지웠는데 %v에 남아 있다", secret, files)
		}
	}
	if got := len(find(t, h, "")); got != 2 {
		t.Errorf("다른 기록이 %d개, 기대한 값 2개", got)
	}
}

func TestDeleteSession(t *testing.T) {
	h := open(t, t.TempDir())
	at := time.Unix(100, 0)
	closed, opened := &Session{StartedAt: at, EndedAt: at}, &Session{StartedAt: at}
	for _, s := range []*Session{closed, opened} {
		if err := h.SaveSession(s); err != nil {
			t.Fatal(err)
		}
		if err := h.Save(&Command{SessionID: s.ID, Text: "ls", StartedAt: at}); err != nil {
			t.Fatal(err)
		}
		if err := h.Ask(&Turn{SessionID: s.ID, Prompt: "1", AskedAt: at}); err != nil {
			t.Fatal(err)
		}
	}
	sizes := func(want ...int) {
		t.Helper()
		for i, s := range []*Session{closed, opened} {
			if size, err := h.SessionSize(s.ID); err != nil || size != want[i] {
				t.Errorf("세션 %d의 기록이 %d개(오류 %v), 기대한 값 %d개", s.ID, size, err, want[i])
			}
		}
	}
	sizes(2, 2)
	if err := h.DeleteSession(closed.ID); err != nil {
		t.Fatal(err)
	}
	sizes(0, 2)
	if err := h.DeleteSession(opened.ID); err != nil {
		t.Fatal(err)
	}
	sizes(0, 0)
	var left int64
	if err := h.db.QueryRow(`SELECT id FROM sessions`).Scan(&left); err != nil || left != opened.ID {
		t.Errorf("열려 있는 세션만 남아야 하는데 %d(오류 %v)", left, err)
	}
}

// 실행 중에 지운 명령은 끝난 뒤에 되살아나거나, 그 번호를 물려받은 다른 칸의 명령을 덮어쓰면 안 된다.
func TestDeleteWhileRunning(t *testing.T) {
	h := open(t, t.TempDir())
	at := time.Unix(100, 0)
	running := &Command{SessionID: 1, Text: "running", StartedAt: at}
	if err := h.Save(running); err != nil {
		t.Fatal(err)
	}
	if err := h.Delete(Entry{Command: running}); err != nil {
		t.Fatal(err)
	}
	other := &Command{SessionID: 2, Text: "other", StartedAt: at}
	if err := h.Save(other); err != nil {
		t.Fatal(err)
	}
	if other.ID != running.ID {
		t.Fatalf("번호를 다시 쓰는 상황이어야 하는데 %d와 %d", running.ID, other.ID)
	}
	running.EndedAt, running.Exited, running.Output = at, true, "running의 출력"
	if err := h.Save(running); err != nil {
		t.Fatal(err)
	}
	found := find(t, h, "")
	if len(found) != 1 || found[0].Text != "other" || !found[0].Running() {
		t.Errorf("다른 칸의 명령이 달라졌다: %+v", found)
	}
}

func TestSessionList(t *testing.T) {
	h := open(t, t.TempDir())
	at := func(seconds int64) time.Time { return time.Unix(seconds, 0) }
	var ids []int64
	for i, directory := range []string{"/work", "/empty", "/shell"} {
		s := &Session{Directory: directory, StartedAt: at(int64(100 * i))}
		if err := h.SaveSession(s); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, s.ID)
	}
	for _, c := range []*Command{
		{SessionID: ids[0], Text: "claude", StartedAt: at(10)},
		{SessionID: ids[0], Text: "ls", StartedAt: at(30), Output: "배포.txt"},
		{SessionID: ids[2], Text: "make", StartedAt: at(210)},
		{Text: "세션 없는 옛 기록 배포", StartedAt: at(1)},
	} {
		if err := h.Save(c); err != nil {
			t.Fatal(err)
		}
	}
	if err := h.Ask(&Turn{SessionID: ids[0], Prompt: "1", Question: "질문", AskedAt: at(10)}); err != nil {
		t.Fatal(err)
	}

	list := func(word string, want ...Summary) {
		t.Helper()
		found, err := h.Sessions(word)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.EqualFunc(found, want, func(a, b Summary) bool {
			return a.ID == b.ID && a.Commands == b.Commands && a.Turns == b.Turns && a.Question == b.Question && a.Command == b.Command
		}) {
			t.Errorf("%q로 찾은 세션이 %+v, 기대한 값 %+v", word, found, want)
		}
	}
	work := Summary{Session: Session{ID: ids[0]}, Commands: 2, Turns: 1, Question: "질문", Command: "claude"}
	shell := Summary{Session: Session{ID: ids[2]}, Commands: 1, Command: "make"}
	list("", shell, work) // 기록이 없는 세션은 나오지 않는다
	list("배포", work)
	list("없는 말")

	// 세션 하나를 볼 때는 한 일의 순서대로 나와야 한다. claude를 켠 시각과 질문한 시각이 같아도 명령이 먼저다.
	for kind, want := range map[Kind]string{All: "claude 질문 ls", Commands: "claude ls", Turns: "질문"} {
		found, err := h.Find(Query{Session: ids[0], Kind: kind})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, e := range found {
			if e.Turn != nil {
				got = append(got, e.Turn.Question)
			} else {
				got = append(got, e.Command.Text)
			}
		}
		if strings.Join(got, " ") != want {
			t.Errorf("종류 %d의 기록이 %q, 기대한 값 %q", kind, got, want)
		}
	}
	if h.Bytes() == 0 {
		t.Error("기록 파일의 크기가 0일 수 없다")
	}
}
