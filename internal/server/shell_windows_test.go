package server

import (
	"strings"
	"testing"

	"exgo/internal/message"
)

// 새 탭은 옮겨 간 폴더에서 열리고, 명령이 실행 중인 칸은 물어본 다음 닫아야 한다.
func TestPowerShellPane(t *testing.T) {
	a := startOne(t, t.TempDir(), "", 80)
	a.mu.Lock()
	a.desktop = true
	a.startFeeds()
	first := a.active.panes[0]
	a.mu.Unlock()
	d := desk{app: a}
	folder := t.TempDir()
	d.do(message.Action{Do: "input", Pane: first.Key, Text: "cd '" + folder + "'\r"})
	in := func(what string) {
		t.Helper()
		waitFor(t, what, func() bool {
			a.mu.Lock()
			defer a.mu.Unlock()
			return a.active != nil && a.active.focused().Folder() == folder && !a.active.focused().Running()
		})
	}
	in("옮겨 간 폴더를 따라가야 한다")
	d.do(message.Action{Do: "newTab"})
	if tabCount(a) != 2 {
		t.Fatal("탭이 둘이어야 한다")
	}
	in("새 탭은 옮겨 간 폴더에서 열려야 한다")

	second := a.focused()
	d.do(message.Action{Do: "input", Pane: second.Key, Text: "Start-Sleep 60\r"})
	waitFor(t, "실행 중인 명령이 탭 이름에 나와야 한다", func() bool {
		a.mu.Lock()
		defer a.mu.Unlock()
		return second.Running() && strings.HasSuffix(a.active.name(), "·Start-Sleep")
	})
	d.do(message.Action{Do: "close"})
	a.mu.Lock()
	if notice := a.state().Notice; !strings.Contains(notice, "실행 중인 명령이 있어요") || !strings.Contains(notice, "⌘W") {
		t.Errorf("닫기 전에 물어봐야 하는데 알림이 %q", notice)
	}
	a.mu.Unlock()
	if tabCount(a) != 2 {
		t.Error("한 번 눌렀을 때는 닫히지 않아야 한다")
	}
	d.do(message.Action{Do: "input", Pane: second.Key, Text: "\x1b[I"}) // 창이 선택됐다는 신호는 키가 아니라서, 물어본 것이 그대로여야 한다
	d.do(message.Action{Do: "close"})
	waitFor(t, "한 번 더 누르면 닫혀야 한다", func() bool { return tabCount(a) == 1 })
	in("남은 탭은 그대로여야 한다")
}

// Claude와 나눈 대화를 저장하고, 시크릿 모드에서는 저장하지 않고, 찾은 대화를 새 탭에서 이을 수 있어야 한다.
func TestPowerShellTalk(t *testing.T) {
	dir, folder := t.TempDir(), t.TempDir()
	a := startOne(t, dir, "", 80)
	if a.history == nil || a.greeting != talkGreeting {
		t.Fatalf("기록 파일을 열어야 하는데 오류 %v, 인사 %q", a.unavailable, a.greeting)
	}
	a.mu.Lock()
	a.desktop = true
	a.startFeeds()
	p := a.active.panes[0]
	a.mu.Unlock()
	d := desk{app: a}
	talk := func(prompt, question, answer string) {
		a.hearClaude(&message.Claude{Pane: p.Key, Event: message.Asked, Conversation: "talk-1", Prompt: prompt, Directory: folder, Text: question})
		a.hearClaude(&message.Claude{Pane: p.Key, Event: message.Answered, Conversation: "talk-1", Prompt: prompt, Directory: folder, Text: answer})
	}
	find := func(word string) []message.Row {
		t.Helper()
		found := d.do(message.Action{Do: "find", Text: word, Search: 1}).Found
		if found.Error != "" {
			t.Fatal(found.Error)
		}
		return found.Rows
	}
	talk("1", "배포는 어떻게 해?", "build.ps1을 실행하세요")
	d.do(message.Action{Do: "secret"})
	if a.mu.Lock(); !p.Private() || a.notice != secretGuide {
		t.Errorf("시크릿 모드가 켜져야 하는데 %v, 알림 %q", p.Private(), a.notice)
	}
	a.mu.Unlock()
	talk("2", "비밀번호는 hunter2야", "알겠어요")
	d.do(message.Action{Do: "secret"})
	if rows := find(""); len(rows) != 1 || rows[0].Kind != "turn" || rows[0].Title != "배포는 어떻게 해?" {
		t.Fatalf("시크릿 모드가 아닐 때의 대화 하나만 남아야 하는데 %+v", rows)
	}
	if rows := find("BUILD.PS1"); len(rows) != 1 {
		t.Fatalf("답변에서 대소문자를 가리지 않고 찾아야 하는데 %+v", rows)
	}

	if r := d.do(message.Action{Do: "again", Search: 1, Number: 0}).Record; !r.Close || r.Problem != "" {
		t.Fatalf("이어 갈 수 있어야 하는데 %+v", r)
	}
	waitFor(t, "새 탭의 프롬프트에 명령이 적혀야 한다", func() bool {
		a.mu.Lock()
		defer a.mu.Unlock()
		p := a.active.focused()
		return len(a.tabs) == 2 && p.Folder() == folder && !p.Running() && strings.Contains(strings.ReplaceAll(p.Screen.String(), "\n", ""), "claude --resume talk-1")
	})

	find("배포")
	d.do(message.Action{Do: "delete", Search: 1, Number: 0})
	if rows := find(""); len(rows) != 0 {
		t.Errorf("지운 대화가 남아 있다: %+v", rows)
	}
}
