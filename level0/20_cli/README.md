# 20장. 명령줄 도구

옵션을 받고, 다른 프로그램을 실행하고, Ctrl+C에 깔끔하게 끝나는 도구를 만들어요.

```bash
cd ~/Desktop/exGo/level0 && go run ./20_cli -n 2 -upper hello go
```

## 옵션 받기: flag

```go
	count := flag.Int("n", 1, "되풀이할 `횟수`")
	upper := flag.Bool("upper", false, "영어를 대문자로 바꾼다")
```

이름, 기본값, 설명 순서예요. `flag.Parse()`를 부르면 값이 채워져요. 돌려받은 건 포인터라서 쓸 때 `*count`라고 해요 (7장).

| 얻고 싶은 것 | 방법 |
|---|---|
| 옵션을 뺀 나머지 | `flag.Args()` |
| 전부 그대로 | `os.Args`. 0번은 프로그램 이름이에요 |
| 환경 변수 | `os.Getenv("SHELL")` |

설명을 적어 두면 `-h`가 저절로 만들어져요. **옵션은 나머지 말보다 앞에 써야 해요.** `flag`는 옵션이 아닌 말을 만나면 멈추거든요.

## 좋은 도구의 습관

- 결과는 `os.Stdout`에, 오류는 `os.Stderr`에 써요. 그래야 결과만 파일로 저장할 수 있어요.
- 성공하면 종료 코드 0, 실패하면 1로 끝나요. 다른 스크립트가 성공했는지 알 수 있어요.
- 오류에는 무엇이 틀렸고 어떻게 고치는지 적어요.

`os.Exit`은 **`defer`를 실행하지 않고 바로 끝내요.** 그래서 `main`의 맨 끝에서만 부르고, 일은 다른 함수에서 해요.

## 다른 프로그램 실행하기

| 방법 | 언제 |
|---|---|
| `cmd.Output()` | 결과를 받아 올 때 |
| `cmd.Run()` | 끝날 때까지 기다리기만 할 때 |
| `cmd.Start()` 다음 `cmd.Wait()` | 띄워 놓고 다른 일을 할 때 |

`exec.Command("ls", "-l", 이름)`처럼 **인자를 하나씩 나눠** 넣어요. 셸을 거치지 않아서 이름에 빈칸이나 `;`이 있어도 안전해요. `sh -c`에 사용자가 쓴 글자를 이어 붙이면, 그 글자가 명령으로 실행될 수 있으니 피하세요.

## Ctrl+C 받기

Ctrl+C를 누르면 운영체제가 `SIGINT`라는 **시그널**을 보내고, 프로그램은 그 자리에서 끝나요. 정리할 일이 있으면 시그널을 직접 받아야 해요.

```go
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	fmt.Println("Ctrl+C를 누르면 끝나요")
	<-ctx.Done()
```

시그널이 오면 14장의 context가 취소돼요. 서버처럼 오래 도는 프로그램에서 이 모양을 그대로 쓰면 돼요. `-wait`를 붙여 실행하고 Ctrl+C를 눌러 보세요.

## 실행 결과

```text
$ go run ./20_cli -n 2 -upper hello go
HELLO GO
HELLO GO
$ go run ./20_cli -n 0 hello
오류: -n은 1 이상이어야 해요: 0
exit status 1
$ go run ./20_cli -h
Usage of 20_cli:
  -info
    	다른 프로그램을 실행해 본다
  -n 횟수
    	되풀이할 횟수 (default 1)
  -upper
    	영어를 대문자로 바꾼다
  -wait
    	Ctrl+C를 누를 때까지 기다린다
$ go run ./20_cli -info
셸: /bin/zsh
운영체제: Darwin
정렬: [가 나 다]
종료 코드: 3
```

`exit status 1`은 프로그램이 실패 코드로 끝났다고 `go run`이 알려 주는 말이에요.

## 진짜 명령으로 만들기

```bash
cd ~/Desktop/exGo/level0 && go build -o hello-tool ./20_cli
```

`./hello-tool -n 3 안녕`으로 실행해요. 같은 종류의 칩을 쓰는 맥이라면 Go가 없어도 이 파일 하나로 돌아가요.

다른 운영체제용도 만들 수 있어요.

```bash
cd ~/Desktop/exGo/level0 && GOOS=linux GOARCH=amd64 go build -o hello-linux ./20_cli
```

만든 파일 두 개는 연습용이니 확인한 뒤 지워도 돼요.

## 연습 문제

숫자 여러 개를 받아 합을 출력하는 도구를 만들어 보세요. 숫자가 아닌 것이 있으면 무엇이 틀렸는지 알려 주고 종료 코드 1로 끝내세요.

<details>
<summary>정답</summary>

```go
package main

import (
	"fmt"
	"os"
	"strconv"
)

func sum(words []string) (int, error) {
	total := 0
	for _, word := range words {
		n, err := strconv.Atoi(word)
		if err != nil {
			return 0, fmt.Errorf("숫자가 아니에요: %q", word)
		}
		total += n
	}
	return total, nil
}

func main() {
	total, err := sum(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "오류:", err)
		os.Exit(1)
	}
	fmt.Println(total)
}
```

</details>

## 우리 프로젝트에서는

- 모든 단계가 `main`은 오류만 처리하고 일은 `run`에서 하는 모양이에요. 그래야 `defer`로 예약한 터미널 복구가 꼭 실행돼요.
- [level4/client.go](../../level4/client.go)의 `startServer`는 `exec.Command`로 자기 자신을 한 번 더 실행해요.
- 창 크기가 바뀌면 오는 `SIGWINCH`도 시그널이에요.

---

[목차](../README.md) · 다음: [21장. 웹 서버와 클라이언트](../21_http/README.md)
