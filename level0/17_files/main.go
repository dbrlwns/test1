// 17장. 파일을 읽고 쓰기.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "오류:", err)
		os.Exit(1)
	}
}

func run() error {
	dir, err := os.MkdirTemp("", "go-files-") // 연습용 임시 폴더
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "memo.txt")

	fmt.Println("== 통째로 쓰고 읽기")
	if err := os.WriteFile(path, []byte("첫째 줄\n둘째 줄\n"), 0o644); err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	fmt.Print(string(data))

	fmt.Println("== 뒤에 덧붙이기")
	if err := appendLine(path, "셋째 줄"); err != nil {
		return err
	}
	if err := printLines(path); err != nil {
		return err
	}

	fmt.Println("== 복사하기")
	copied := filepath.Join(dir, "copy.txt")
	size, err := copyFile(copied, path)
	if err != nil {
		return err
	}
	fmt.Println(size, "바이트 복사")

	fmt.Println("== 읽을 수 있는 것이면 무엇이든")
	file, err := os.Open(copied)
	if err != nil {
		return err
	}
	defer file.Close()
	fromFile, err := countLines(file)
	if err != nil {
		return err
	}
	fromText, err := countLines(strings.NewReader("가\n나\n"))
	if err != nil {
		return err
	}
	fmt.Println("파일:", fromFile, "문자열:", fromText)

	fmt.Println("== 폴더 보기")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		fmt.Println(entry.Name(), filepath.Ext(entry.Name()), entry.IsDir())
	}

	fmt.Println("== 없는 파일")
	_, err = os.ReadFile(filepath.Join(dir, "없음.txt"))
	fmt.Println(errors.Is(err, os.ErrNotExist))
	return nil
}

func appendLine(path, line string) error {
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(file, line)
	return errors.Join(err, file.Close()) // 쓰기는 닫을 때도 실패할 수 있다
}

// printLines는 한 줄씩 읽어서 큰 파일도 메모리를 조금만 쓴다.
func printLines(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for n := 1; scanner.Scan(); n++ {
		fmt.Printf("%d: %s\n", n, scanner.Text())
	}
	return scanner.Err()
}

func copyFile(to, from string) (int64, error) {
	source, err := os.Open(from)
	if err != nil {
		return 0, err
	}
	defer source.Close()
	target, err := os.Create(to)
	if err != nil {
		return 0, err
	}
	size, err := io.Copy(target, source) // 받는 곳이 먼저다
	return size, errors.Join(err, target.Close())
}

func countLines(r io.Reader) (int, error) {
	scanner := bufio.NewScanner(r)
	n := 0
	for scanner.Scan() {
		n++
	}
	return n, scanner.Err()
}
