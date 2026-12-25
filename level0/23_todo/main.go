// 23장. 명령줄 할 일 목록.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const usage = `사용법:
  add 할 일    추가
  list         보기
  done 번호    끝냄 표시
  rm 번호      지우기`

func main() {
	path := flag.String("file", "todo.json", "저장할 `파일`")
	flag.Parse()
	if err := run(flag.Args(), *path, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "오류:", err)
		os.Exit(1)
	}
}

// run은 명령 하나를 처리한다. 읽고, 바꾸고, 저장하는 순서는 모든 명령이 같다.
func run(args []string, path string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("명령을 적어 주세요\n" + usage)
	}
	command, rest := args[0], args[1:]

	todos, err := load(path)
	if err != nil {
		return err
	}
	switch command {
	case "add":
		text := strings.TrimSpace(strings.Join(rest, " "))
		if text == "" {
			return errors.New("할 일을 적어 주세요")
		}
		t := todos.add(text)
		fmt.Fprintf(out, "추가: %d. %s\n", t.ID, t.Text)
	case "list":
		show(out, todos)
		return nil // 바뀐 것이 없으니 저장하지 않는다
	case "done", "rm":
		id, err := parseID(rest)
		if err != nil {
			return err
		}
		change := todos.finish
		if command == "rm" {
			change = todos.remove
		}
		if err := change(id); err != nil {
			return err
		}
		show(out, todos)
	default:
		return fmt.Errorf("모르는 명령이에요: %s\n%s", command, usage)
	}
	return todos.save(path)
}

func parseID(args []string) (int, error) {
	if len(args) != 1 {
		return 0, errors.New("번호를 하나 적어 주세요")
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		return 0, fmt.Errorf("번호가 아니에요: %q", args[0])
	}
	return id, nil
}

func show(out io.Writer, todos list) {
	if len(todos) == 0 {
		fmt.Fprintln(out, "할 일이 없어요")
		return
	}
	for _, t := range todos {
		mark := " "
		if t.Done {
			mark = "x"
		}
		fmt.Fprintf(out, "[%s] %d. %s\n", mark, t.ID, t.Text)
	}
}
