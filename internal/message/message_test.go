package message

import (
	"net"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// 이름이 exGo였을 때의 기록 폴더를 새 이름으로 옮겨서 이어 쓴다.
func TestDataDirInheritsOldName(t *testing.T) {
	home, err := os.MkdirTemp("/tmp", "ttyl") // t.TempDir은 소켓 경로로 쓰기에 너무 길다
	if runtime.GOOS == "windows" {
		home, err = os.MkdirTemp("", "ttyl")
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(home) })
	t.Setenv("HOME", home)
	t.Setenv("LocalAppData", home)
	now, err := DataDir() // 아무것도 없으면 새로 만든다
	if err != nil || filepath.Base(now) != "ttyl" {
		t.Fatalf("새 폴더: %q, %v", now, err)
	}
	old := filepath.Join(filepath.Dir(now), "exgo")
	put := func(dir, text string) {
		t.Helper()
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "history.db"), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	check := func(when, wantDir, wantText string) {
		t.Helper()
		dir, err := DataDir()
		if err != nil || dir != wantDir {
			t.Fatalf("%s: 폴더 %q, 원하는 것 %q, 오류 %v", when, dir, wantDir, err)
		}
		if text, err := os.ReadFile(filepath.Join(dir, "history.db")); string(text) != wantText {
			t.Fatalf("%s: 기록 %q, 원하는 것 %q, 오류 %v", when, text, wantText, err)
		}
	}

	os.Remove(now)
	put(old, "옛 기록")
	server, err := net.Listen("unix", SocketPath(old))
	if err != nil {
		t.Fatal(err)
	}
	check("옛 서버가 돌고 있을 때", old, "옛 기록")
	server.Close()
	check("옛 서버가 끝난 뒤", now, "옛 기록")
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Error("옛 폴더가 남아 있다")
	}
	put(old, "다른 기록")
	check("둘 다 있을 때", now, "옛 기록")
	check("한 번 더", now, "옛 기록")
	if text, _ := os.ReadFile(filepath.Join(old, "history.db")); string(text) != "다른 기록" {
		t.Error("옛 폴더를 건드렸다")
	}
}
