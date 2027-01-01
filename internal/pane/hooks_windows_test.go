package pane

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"ttyl/internal/history"
)

// PowerShell이 옮겨 간 폴더와 실행 중인 명령을 알려 줘야 한다. 출력은 기록하지 않는다.
func TestPowerShellHooks(t *testing.T) {
	home, err := filepath.EvalSymlinks(t.TempDir()) // RUNNER~1 같은 짧은 이름을 긴 이름으로 바꾼다. PowerShell은 긴 이름으로 알려 준다
	if err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(home, "한글 폴더's")
	if err := os.Mkdir(other, 0o700); err != nil {
		t.Fatal(err)
	}
	setConsoleCtrlHandler.Call(0, 1) // 앱을 켠 프로그램이 Ctrl+C를 무시하는 상태였을 때를 흉내 낸다
	p, err := New(80, 24, home, Hooks{})
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var saved []history.Command
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 4096)
		for {
			n, err := p.Read(buf)
			mu.Lock()
			for _, c := range p.Update(buf[:n]) {
				saved = append(saved, *c)
			}
			mu.Unlock()
			if err != nil {
				p.Close()
				return
			}
		}
	}()
	wait := func(what string, ok func() bool) {
		t.Helper()
		for late := time.Now().Add(20 * time.Second); ; time.Sleep(20 * time.Millisecond) {
			mu.Lock()
			good, folder, command, screen := ok(), p.Folder(), p.Command(), p.Screen.String()
			mu.Unlock()
			if good {
				return
			}
			if time.Now().After(late) {
				t.Fatalf("%s: 폴더 %q, 실행 중 %q\n%s", what, folder, command, screen)
			}
		}
	}
	idle := func(folder string) func() bool {
		return func() bool { return p.recorder.folder == folder && !p.Running() }
	}
	wait("켜지면 폴더를 알려야 한다", idle(home))
	p.Write([]byte("cd *폴더*\r"))
	wait("옮겨 간 폴더를 따라가야 한다", idle(other))
	p.Write([]byte("cd HKLM:\\\r"))
	p.Write([]byte("Start-Sleep 2; 'x' + (40+2) + 'y'\r"))
	wait("실행 중인 명령을 알아야 한다", func() bool { return strings.HasPrefix(p.Command(), "Start-Sleep 2") })
	wait("끝난 것도 알아야 한다", func() bool { return idle(other)() && strings.Contains(p.Screen.String(), "x42y") })
	p.Write([]byte("ping -t localhost\r"))
	wait("ping이 돌아야 한다", func() bool { return p.Command() == "ping -t localhost" && strings.Contains(p.Screen.String(), "ms") })
	p.Write([]byte("\x03"))
	wait("Ctrl+C로 멈춰야 한다", idle(other))
	p.Write([]byte("\r"))
	p.Write([]byte("[string]$env:TTYL_SECRET + 'none'; [Console]::Write([char]27 + ']7717;fake;start;YQ==;YQ==' + [char]7)\r"))
	wait("비밀값은 지워지고, 흉내 낸 표시는 무시해야 한다", func() bool { return strings.Contains(p.Screen.String(), "\nnone") && idle(other)() })
	p.Write([]byte(" echo secret; Start-Sleep 1\r")) // 빈칸으로 시작했다
	wait("기록하지 않아도 실행 중인 것은 알아야 한다", func() bool { return p.Running() })
	wait("끝나야 한다", idle(other))
	mu.Lock()
	var texts []string
	for i, c := range saved { // 시작할 때와 끝날 때 두 번 온다
		if c.Output != "" || c.Exited || c.Directory == "" || c.EndedAt.IsZero() != (i%2 == 0) {
			t.Errorf("%d번째로 저장할 명령이 %+v", i, c)
		}
		if i%2 == 0 {
			texts = append(texts, c.Text)
		}
	}
	if all := strings.Join(texts, "|"); len(texts) != 5 || !strings.HasPrefix(all, `cd *폴더*|cd HKLM:\|Start-Sleep 2;`) || strings.Contains(all, "secret") {
		t.Errorf("저장할 명령이 %q", texts)
	}
	if !p.Records() || p.RecordsOutput() {
		t.Errorf("Records %v, RecordsOutput %v", p.Records(), p.RecordsOutput())
	}
	p.Prepare("echo a\recho b")
	if keys := p.Prepared(); keys != nil {
		t.Errorf("여러 줄은 바로 실행되므로 적지 않아야 하는데 %q", keys)
	}
	p.Prepare("echo a")
	if keys := p.Prepared(); string(keys) != "echo a" {
		t.Errorf("적을 글자가 %q", keys)
	}
	mu.Unlock()
	p.Hangup()
	waitClosed(t, done)
}
