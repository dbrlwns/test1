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
	d.do(message.Action{Do: "close"})
	waitFor(t, "한 번 더 누르면 닫혀야 한다", func() bool { return tabCount(a) == 1 })
	in("남은 탭은 그대로여야 한다")
	d.do(message.Action{Do: "secret"})
	if first.Private() {
		t.Error("기록하지 않는 칸은 시크릿 모드가 되지 않아야 한다")
	}
}
