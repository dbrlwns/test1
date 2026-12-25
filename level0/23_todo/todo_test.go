package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 진짜로 쓰듯이 명령을 차례로 실행하고, 마지막 출력을 확인한다.
func TestCommands(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.json")
	steps := []struct {
		args string
		want string
	}{
		{"list", "할 일이 없어요\n"},
		{"add 우유 사기", "추가: 1. 우유 사기\n"},
		{"add 책 읽기", "추가: 2. 책 읽기\n"},
		{"done 1", "[x] 1. 우유 사기\n[ ] 2. 책 읽기\n"},
		{"rm 1", "[ ] 2. 책 읽기\n"},
		{"add 운동", "추가: 3. 운동\n"},
		{"list", "[ ] 2. 책 읽기\n[ ] 3. 운동\n"},
	}
	for _, step := range steps {
		var out strings.Builder
		if err := run(strings.Fields(step.args), path, &out); err != nil {
			t.Fatalf("%s: %v", step.args, err)
		}
		if out.String() != step.want {
			t.Errorf("%s의 출력 %q, 기대한 값 %q", step.args, out.String(), step.want)
		}
	}
}

func TestMistakes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.json")
	for _, args := range []string{"", "add", "done", "done 하나", "없는명령"} {
		if err := run(strings.Fields(args), path, &strings.Builder{}); err == nil {
			t.Errorf("%q: 오류가 나야 한다", args)
		}
	}
	if err := run([]string{"done", "7"}, path, &strings.Builder{}); !errors.Is(err, errNotFound) {
		t.Errorf("없는 번호의 오류 = %v", err)
	}
}

func TestBrokenFileIsKept(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.json")
	if err := os.WriteFile(path, []byte("망가진 내용"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"add", "운동"}, path, &strings.Builder{}); err == nil {
		t.Fatal("망가진 파일을 읽었는데 오류가 없다")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "망가진 내용" {
		t.Errorf("원래 파일이 바뀌었다: %q, %v", data, err)
	}
}
