package pane

import (
	"os"
	"strings"
	"testing"
	"time"
)

// 이 파일의 테스트는 맥과 윈도우에서 모두 돈다. 윈도우의 가짜 터미널이 되는지 가장 먼저 확인할 때 쓴다.

// startPane은 진짜 셸로 칸을 띄우고, 셸이 끝날 때까지 출력을 읽는다. 끝나면 done을 닫는다.
func startPane(t *testing.T) (p *Pane, saw func(string), done chan struct{}) {
	t.Helper()
	t.Setenv("SHELL", "/bin/sh") // 윈도우에서는 쓰지 않는다
	p, err := New(80, 24, t.TempDir(), Hooks{})
	if err != nil {
		t.Fatal(err)
	}
	outputs := make(chan string, 1000)
	done = make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 4096)
		for {
			n, err := p.Read(buf)
			p.Update(buf[:n]) // 셸이 켜지면서 묻는 말에 답해야 한다
			outputs <- string(buf[:n])
			if err != nil {
				p.Close()
				return
			}
		}
	}()
	all := ""
	return p, func(want string) {
		t.Helper()
		late := time.After(20 * time.Second) // PowerShell은 처음 켜질 때 오래 걸린다
		for !strings.Contains(all, want) {
			select {
			case output := <-outputs:
				all += output
			case <-late:
				t.Fatalf("%q가 나와야 하는데 %q", want, all)
			}
		}
	}, done
}

func waitClosed(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("셸이 끝나면 읽기도 끝나야 한다")
	}
}

func TestTerminal(t *testing.T) {
	p, saw, done := startPane(t)
	if folder := p.Folder(); folder == "" {
		t.Error("셸이 있는 폴더를 알아야 한다")
	} else if _, err := os.Stat(folder); err != nil {
		t.Error(err)
	}
	p.Write([]byte("echo x$((40+2))y\r")) // sh와 PowerShell이 모두 계산한다
	saw("x42y")                           // 42만 찾으면 프롬프트에 보이는 임시 폴더의 번호와 헷갈릴 수 있다
	p.terminal.resize(100, 30)
	p.Write([]byte("exit\r"))
	waitClosed(t, done)
}

func TestHangup(t *testing.T) {
	p, saw, done := startPane(t)
	p.Write([]byte("echo ready\r"))
	saw("ready")
	p.Hangup()
	waitClosed(t, done)
	p.terminal.resize(90, 20) // 끝난 칸의 크기를 바꿔도 멈추거나 죽지 않아야 한다
}
