package pane

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// PowerShell이 옮겨 간 폴더와 실행 중인 명령을 알려 줘야 한다. 기록은 하지 않는다.
func TestPowerShellHooks(t *testing.T) {
	home := t.TempDir()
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
	saved := 0
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 4096)
		for {
			n, err := p.Read(buf)
			mu.Lock()
			saved += len(p.Update(buf[:n]))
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
	p.Write([]byte("[string]$env:EXGO_SECRET + 'none'; [Console]::Write([char]27 + ']7717;fake;start;YQ==;YQ==' + [char]7)\r"))
	wait("비밀값은 지워지고, 흉내 낸 표시는 무시해야 한다", func() bool { return strings.Contains(p.Screen.String(), "\nnone") && idle(other)() })
	mu.Lock()
	if saved != 0 || !p.Records() || p.RecordsCommands() {
		t.Errorf("명령은 기록하지 않아야 하는데 저장할 명령이 %d개, Records %v, RecordsCommands %v", saved, p.Records(), p.RecordsCommands())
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
