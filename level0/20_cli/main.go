// 20장. 명령줄 도구 만들기.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
)

func main() {
	count := flag.Int("n", 1, "되풀이할 `횟수`")
	upper := flag.Bool("upper", false, "영어를 대문자로 바꾼다")
	info := flag.Bool("info", false, "다른 프로그램을 실행해 본다")
	wait := flag.Bool("wait", false, "Ctrl+C를 누를 때까지 기다린다")
	flag.Parse()

	var err error
	switch {
	case *info:
		err = runOthers()
	case *wait:
		waitForStop()
	default:
		err = echo(flag.Args(), *count, *upper) // 옵션을 뺀 나머지
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "오류:", err)
		os.Exit(1)
	}
}

func echo(words []string, count int, upper bool) error {
	if len(words) == 0 {
		return errors.New("출력할 말을 적어 주세요. 사용법은 -h로 볼 수 있어요")
	}
	if count < 1 {
		return fmt.Errorf("-n은 1 이상이어야 해요: %d", count)
	}
	text := strings.Join(words, " ")
	if upper {
		text = strings.ToUpper(text)
	}
	for range count {
		fmt.Println(text)
	}
	return nil
}

func runOthers() error {
	fmt.Println("셸:", os.Getenv("SHELL"))

	// 결과를 받아 오기
	out, err := exec.Command("uname", "-s").Output()
	if err != nil {
		return err
	}
	fmt.Println("운영체제:", strings.TrimSpace(string(out)))

	// 입력을 넣어 주기
	sorted := exec.Command("sort")
	sorted.Stdin = strings.NewReader("다\n가\n나\n")
	out, err = sorted.Output()
	if err != nil {
		return err
	}
	fmt.Println("정렬:", strings.Fields(string(out)))

	// 실패 알아내기
	err = exec.Command("sh", "-c", "exit 3").Run()
	var failed *exec.ExitError
	if errors.As(err, &failed) {
		fmt.Println("종료 코드:", failed.ExitCode())
	}
	return nil
}

func waitForStop() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	fmt.Println("Ctrl+C를 누르면 끝나요")
	<-ctx.Done()
	fmt.Println("정리하고 끝내요")
}
