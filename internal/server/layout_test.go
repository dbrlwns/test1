package server

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"exgo/internal/history"
	"exgo/internal/message"
	"exgo/internal/pane"
)

// text는 칸의 화면에 보이는 글자다.
func text(a *app, p *pane.Pane) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return p.Screen.Render()
}

func atPrompt(t *testing.T, a *app, p *pane.Pane) {
	t.Helper()
	waitFor(t, "프롬프트가 나와야 한다", func() bool {
		a.mu.Lock()
		defer a.mu.Unlock()
		return p.AtPrompt()
	})
}

// talk는 칸에서 Claude를 켜고 대화하는 것을 흉내 낸다.
func talk(t *testing.T, a *app, p *pane.Pane, conversation string, event message.Event) {
	t.Helper()
	p.Write([]byte("/bin/sleep 100\r"))
	defer func() {
		if t.Failed() {
			t.Log(text(a, p))
		}
	}()
	waitFor(t, "명령이 실행돼야 한다", func() bool {
		a.mu.Lock()
		defer a.mu.Unlock()
		return p.Running()
	})
	a.hearClaude(&message.Claude{Pane: p.Key, Event: event, Conversation: conversation, Prompt: "1", Directory: "/"})
}

// 한 칸만 크게 보고, 그대로 옆 칸으로 옮겨 가고, 되돌리면 원래 비율이어야 한다.
func TestZoom(t *testing.T) {
	a := startOne(t, t.TempDir(), silent, 81)
	keys := keyboard{app: a}
	z := commandKey + "z"
	keys.press([]byte(z))
	if a.active.zoomed || a.notice == "" {
		t.Error("칸이 하나면 크게 보지 않고 이유를 알려 줘야 한다")
	}
	keys.press([]byte(commandKey + "n" + commandKey + "r\x1b[D\r"))
	left, right := a.active.panes[0], a.active.panes[1]
	show(a, left, "LEFT")
	show(a, right, "RIGHT")
	want := paneWidths(a)
	w := openWindow(a)

	keys.press([]byte(z))
	screen := strings.Join(w.lines(), "\n")
	if right.Screen.Width() != 81 || !strings.Contains(screen, "RIGHT") || strings.Contains(screen, "LEFT") || strings.Contains(screen, "│") {
		t.Errorf("오른쪽 칸만 창 전체에 보여야 하는데:\n%s", screen)
	}
	if !strings.Contains(screen, "크게 보는 중(Z)") {
		t.Error("크게 보는 중이라고 알려 줘야 한다")
	}
	for name, key := range map[string]string{"크기 조절": commandKey + "r\x1b[C\r", "똑같이": commandKey + "r=\r", "위아래": commandKey + "s"} {
		ratio := a.active.ratio
		keys.press([]byte(key))
		if a.active.ratio != ratio || a.active.stacked {
			t.Errorf("%s: 보이지 않는 배치가 바뀌었다", name)
		}
	}
	keys.press([]byte(click(1, 1))) // 가려진 왼쪽 칸이 있던 자리
	if a.focused() != right {
		t.Error("가려진 칸이 눌렸다")
	}

	a.hearClaude(&message.Claude{Pane: left.Key, Event: message.Answered})
	if left.Alert != alertDone || !strings.Contains(a.notice, "가려진 칸의 Claude가 답변을 마쳤어요") {
		t.Errorf("가려진 칸의 답변을 알려야 하는데 표시 %q, 알림 %q", left.Alert, a.notice)
	}
	keys.press([]byte(commandKey + "\x1b[D"))
	if screen := strings.Join(w.lines(), "\n"); !strings.Contains(screen, "LEFT") || strings.Contains(screen, "RIGHT") || left.Alert != "" {
		t.Errorf("크게 보는 채로 왼쪽 칸이 보이고 표시가 사라져야 하는데 표시 %q:\n%s", left.Alert, screen)
	}
	keys.press([]byte(z))
	expectWidths(t, a, "되돌렸을 때", want...)
	if screen := strings.Join(w.lines(), "\n"); !strings.Contains(screen, "LEFT") || !strings.Contains(screen, "RIGHT") {
		t.Errorf("두 칸이 다시 보여야 하는데:\n%s", screen)
	}

	keys.press([]byte(z + commandKey + "w"))
	expect(t, a, 1, 0)
	if a.active.zoomed || a.focused() != right {
		t.Error("크게 보던 칸을 닫으면 남은 칸이 평소처럼 보여야 한다")
	}
}

// 서버가 갑자기 꺼졌다 켜지면 탭, 칸, 폴더, 대화가 돌아와야 한다.
func TestRestoreLayout(t *testing.T) {
	dir := t.TempDir()
	a := startZshIn(t, dir) // 1번 탭: 칸 두 개
	keys := keyboard{app: a}
	folder := filepath.Join(t.TempDir(), "한글 폴더")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	folder, _ = filepath.EvalSymlinks(folder)
	first, second := a.active.panes[0], a.active.panes[1]
	atPrompt(t, a, first)
	atPrompt(t, a, second)
	first.Write([]byte("cd '" + folder + "'\r"))
	waitFor(t, "폴더를 옮겨야 한다", func() bool { return first.Folder() == folder })
	atPrompt(t, a, first)
	talk(t, a, first, "talk-1", message.Resumed) // 이어서 켜기만 하고 아직 묻지 않았다
	keys.press([]byte(commandKey + "s" + commandKey + "r\x1b[B\r" + commandKey + "z"))

	keys.press([]byte(commandKey + "t")) // 2번 탭: 시크릿
	secret := a.focused()
	atPrompt(t, a, secret)
	keys.press([]byte(commandKey + "p"))
	talk(t, a, secret, "talk-secret", message.Asked)
	keys.press([]byte(commandKey + "t")) // 3번 탭: Claude가 꺼진 칸
	closed := a.focused()
	atPrompt(t, a, closed)
	talk(t, a, closed, "talk-closed", message.Asked)
	closed.Write([]byte("\x03"))
	atPrompt(t, a, closed)
	keys.press([]byte(commandKey + "1"))
	a.saveLayout()

	saved, err := os.ReadFile(layoutPath(dir))
	if err != nil || strings.Contains(string(saved), "talk-secret") || strings.Contains(string(saved), "talk-closed") {
		t.Fatalf("시크릿 칸과 꺼진 Claude의 대화는 적지 않아야 하는데 %s(오류 %v)", saved, err)
	}
	if info, err := os.Stat(layoutPath(dir)); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("배치는 나만 읽을 수 있어야 한다: %v(오류 %v)", info.Mode(), err)
	}

	b := startOne(t, dir, "/bin/zsh", 80)
	if len(b.tabs) != 3 || b.active != b.tabs[0] || b.greeting != resumeGreeting {
		t.Fatalf("탭 %d개, 인사 %q", len(b.tabs), b.greeting)
	}
	tab := b.active
	if len(tab.panes) != 2 || !tab.stacked || !tab.zoomed || tab.focus != 0 || tab.ratio != a.tabs[0].ratio {
		t.Errorf("되살린 탭이 %+v, 원래는 %+v", tab, a.tabs[0])
	}
	if !b.tabs[1].panes[0].Private() {
		t.Error("시크릿 모드이던 칸은 되살려도 시크릿이어야 한다")
	}
	waitFor(t, "대화를 잇는 명령이 적혀야 한다", func() bool { return strings.Contains(text(b, tab.panes[0]), "claude --resume talk-1") })
	if got := tab.panes[0].Folder(); got != folder {
		t.Errorf("폴더가 %q, 기대한 값 %q", got, folder)
	}
	if tab.panes[0].Running() {
		t.Error("적어 두기만 하고 실행하지는 않아야 한다")
	}

	// 이어 가지 않은 채 다시 꺼져도 대화를 잃지 않고, 다른 명령을 실행하면 더는 적지 않는다.
	b.saveLayout()
	if saved, _ := os.ReadFile(layoutPath(dir)); !strings.Contains(string(saved), "talk-1") {
		t.Errorf("아직 잇지 않은 대화가 사라졌다: %s", saved)
	}
	tab.panes[0].Write([]byte("\x15echo other\r"))
	waitFor(t, "다른 명령을 실행하면", func() bool { return recorded(t, b, "echo other").Exited })
	b.saveLayout()
	if saved, _ := os.ReadFile(layoutPath(dir)); strings.Contains(string(saved), "talk-1") {
		t.Errorf("잇지 않기로 한 대화가 남았다: %s", saved)
	}
	b.forgetLayout()
	if _, ok := readLayout(dir); ok {
		t.Error("모든 칸을 닫으면 배치를 잊어야 한다")
	}
}

// 배치 파일이 이상해도 켜져야 한다.
func TestBrokenLayout(t *testing.T) {
	for name, content := range map[string]string{
		"JSON이 아님":  `{"tabs":[`,
		"탭이 없음":     `{"active":0,"tabs":[]}`,
		"없는 탭을 봄":   `{"active":3,"tabs":[{"panes":[{}],"ratio":0.5}]}`,
		"칸이 없음":     `{"active":0,"tabs":[{"panes":[],"ratio":0.5}]}`,
		"없는 칸을 고름":  `{"active":0,"tabs":[{"panes":[{}],"focus":1,"ratio":0.5}]}`,
		"말이 안 되는 몫": `{"active":0,"tabs":[{"panes":[{},{}],"ratio":-9}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(layoutPath(dir), []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			a := startOne(t, dir, silent, 80)
			if tabCount(a) != 1 || paneCount(a) != 1 || a.greeting == restoredGreeting {
				t.Errorf("칸 하나로 새로 시작해야 하는데 탭 %d개, 칸 %d개", tabCount(a), paneCount(a))
			}
		})
	}
	// 대화 번호에 다른 명령이 섞여 있으면 셸에 적지 않는다.
	for _, conversation := range []string{"", "a; rm -rf x", "$(x)", "-flag", "a\nb"} {
		if command := resumeCommand(conversation); command != "" {
			t.Errorf("%q로 명령 %q를 만들었다", conversation, command)
		}
	}
}

// serve는 바뀐 배치를 저절로 적어 두고, 출력이 끊이지 않아도 미루지 않고, 모든 칸이 닫히면 지워야 한다.
func TestServeSavesLayout(t *testing.T) {
	dir := t.TempDir()
	a := startOne(t, dir, "/bin/sh", 80)
	ended := make(chan struct{})
	go func() { serve(a, nil, nil); close(ended) }()
	a.send([]byte("while :; do echo busy; sleep 0.05; done\r"))
	a.addTab()
	waitFor(t, "출력이 이어지는 동안에도 배치를 적어야 한다", func() bool {
		saved, ok := readLayout(dir)
		return ok && len(saved.Tabs) == 2
	})
	a.mu.Lock()
	for _, tab := range a.tabs {
		tab.panes[0].Hangup()
	}
	a.mu.Unlock()
	select {
	case <-ended:
	case <-time.After(10 * time.Second):
		t.Fatal("서버가 끝나지 않는다")
	}
	if _, err := os.Stat(layoutPath(dir)); !os.IsNotExist(err) {
		t.Errorf("모든 칸을 닫았는데 배치가 남았다(오류 %v)", err)
	}
}

// 검색 화면에서 고른 명령은 지금 칸에, 대화는 그 폴더의 새 탭에 적어 둬야 한다.
func TestDoAgain(t *testing.T) {
	a := startZsh(t)
	copied := fakeClipboard(t)
	folder, _ := filepath.EvalSymlinks(t.TempDir())
	left := a.active.panes[0]
	atPrompt(t, a, left)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	const command = "echo one\necho two"
	at := time.Now().Add(time.Hour) // 테스트에서 실행한 명령보다 위에 오게
	check(a.history.Save(&history.Command{Text: command, Directory: folder, StartedAt: at, Exited: true, Output: "옛 출력\n둘째 줄"}))
	turn := &history.Turn{Conversation: "talk-9", Prompt: "1", Directory: folder, Question: "needle", AskedAt: at}
	check(a.history.Ask(turn))
	turn.Answer, turn.AnsweredAt = "긴 답변", at
	check(a.history.Answer(turn))

	keys := keyboard{app: a}
	open := func(word string) { keys.press([]byte(commandKey + "/" + word)) }

	open("echo one")
	keys.press([]byte("\x19"))
	if got := copied(); got != "옛 출력\n둘째 줄" || !strings.Contains(a.search.message, "2줄을 복사했어요") {
		t.Errorf("복사한 글이 %q, 알림이 %q", got, a.search.message)
	}
	keys.press([]byte("\x12"))
	if a.covered() || tabCount(a) != 1 {
		t.Fatal("검색 화면이 닫히고, 지금 칸에 적어야 한다")
	}
	waitFor(t, "두 줄이 모두 적혀야 한다", func() bool { return strings.Contains(text(a, left), "echo two") })
	time.Sleep(200 * time.Millisecond)
	if recorded(t, a, "echo one").ID != 0 || left.Running() {
		t.Error("Enter를 누르기 전에 실행됐다")
	}
	keys.press([]byte("\r"))
	waitFor(t, "Enter를 누르면 실행돼야 한다", func() bool { return strings.Contains(text(a, left), "\ntwo") })
	atPrompt(t, a, left)

	open("needle")
	keys.press([]byte("\r\x19")) // 읽는 중에도 된다
	if got := copied(); got != "긴 답변" {
		t.Errorf("복사한 답변이 %q", got)
	}
	keys.press([]byte("\x12"))
	resumed := a.focused()
	if tabCount(a) != 2 || a.covered() {
		t.Fatal("대화는 새 탭에서 이어야 한다")
	}
	waitFor(t, "대화를 잇는 명령이 적혀야 한다", func() bool { return strings.Contains(text(a, resumed), "claude --resume talk-9") })
	if got := resumed.Folder(); got != folder {
		t.Errorf("폴더가 %q, 기대한 값 %q", got, folder)
	}

	// 이미 켜져 있는 대화면 또 열지 않고 그 칸으로 간다.
	resumed.Write([]byte("\x15"))
	talk(t, a, resumed, "talk-9", message.Resumed)
	keys.press([]byte(commandKey + "1"))
	open("needle")
	keys.press([]byte("\x12"))
	if tabCount(a) != 2 || a.focused() != resumed || a.covered() {
		t.Error("켜져 있는 대화의 칸으로 가야 한다")
	}

	// 지금 칸이 바쁘면 명령은 새 탭에 적는다.
	open("echo one")
	keys.press([]byte("\x12"))
	if tabCount(a) != 3 {
		t.Errorf("바쁜 칸 대신 새 탭을 열어야 하는데 탭이 %d개", tabCount(a))
	}

	check(os.RemoveAll(folder))
	keys.press([]byte(commandKey + "1"))
	resumed.Write([]byte("\x03"))
	atPrompt(t, a, resumed)
	open("needle")
	keys.press([]byte("\x12"))
	if tabCount(a) != 4 || a.covered() || !strings.Contains(a.notice, "폴더가 없어져서") {
		t.Errorf("폴더가 없으면 다른 폴더에서 열고 알려야 하는데 탭 %d개, 알림 %q", tabCount(a), a.notice)
	}
	open("")
	keys.press([]byte("\t\t\t\x12")) // 세션 목록에서는 기록을 먼저 골라야 한다
	if a.search.view != viewSessions || a.search.count() == 0 || a.search.message == "" {
		t.Error("세션 목록에서는 무엇을 해야 하는지 알려 줘야 한다")
	}
}
