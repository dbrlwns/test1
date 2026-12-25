# 17장. 파일과 입출력

파일을 읽고 쓰는 방법과, Go가 모든 입출력을 똑같이 다루는 방식을 알아봐요.

```bash
cd ~/Desktop/exGo/level0 && go run ./17_files
```

예제는 임시 폴더에서만 움직이고 끝나면 지워요.

## 무엇을 쓸까요?

| 하고 싶은 일 | 방법 |
|---|---|
| 작은 파일을 통째로 읽기 | `os.ReadFile` |
| 통째로 쓰기. 있던 내용은 사라져요 | `os.WriteFile` |
| 뒤에 덧붙이기 | `os.OpenFile`에 `os.O_APPEND` |
| 큰 파일을 한 줄씩 읽기 | `os.Open` + `bufio.Scanner` |
| 그대로 옮기기 | `io.Copy(받는 곳, 보내는 곳)` |

`0o644`는 파일 권한이에요. 나는 읽고 쓰고, 다른 사람은 읽기만 해요. 나만 봐야 하면 `0o600`을 써요.

## 열었으면 닫아요

```go
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
```

세 단계가 한 묶음이에요. **열고, 오류를 확인하고, 닫기를 예약해요.** 닫지 않으면 열린 파일이 쌓여서 나중에 더 못 열게 돼요.

**쓴 파일은 닫을 때의 오류도 확인하세요.** 디스크가 꽉 찼다는 걸 닫을 때 알게 되기도 해요. `appendLine`은 `errors.Join`으로 쓰기 오류와 닫기 오류를 함께 돌려줘요.

## Reader와 Writer

파일, 네트워크, 키보드, 문자열은 서로 다르지만 "읽는다"는 점은 같아요. Go는 이걸 `io.Reader`라는 약속으로 묶었어요 (8장).

```go
func countLines(r io.Reader) (int, error) {
```

이 함수는 파일도, 문자열도 셀 수 있어요. 테스트할 때 진짜 파일을 만들 필요 없이 `strings.NewReader`로 문자열을 넣으면 돼요.

| 읽을 수 있는 것 (`Reader`) | 쓸 수 있는 것 (`Writer`) |
|---|---|
| `os.Open`한 파일 | `os.Create`한 파일 |
| `os.Stdin` (키보드) | `os.Stdout` (화면) |
| `strings.NewReader("...")` | `strings.Builder`, `bytes.Buffer` |
| 웹 응답의 `Body` | 웹 서버의 `ResponseWriter` |

`io.Copy`는 왼쪽 것을 오른쪽 어디로든 옮겨요. 조금씩 옮기기 때문에 몇 GB짜리 파일도 메모리를 거의 안 써요.

## 경로

경로는 `dir + "/" + name`으로 잇지 말고 `filepath.Join`을 쓰세요. 윈도우에서는 구분 기호가 다르고, 빗금이 겹치는 것도 정리해 줘요.

## 실행 결과

```text
== 통째로 쓰고 읽기
첫째 줄
둘째 줄
== 뒤에 덧붙이기
1: 첫째 줄
2: 둘째 줄
3: 셋째 줄
== 복사하기
33 바이트 복사
== 읽을 수 있는 것이면 무엇이든
파일: 3 문자열: 2
== 폴더 보기
copy.txt .txt false
memo.txt .txt false
== 없는 파일
true
```

## 자주 하는 실수

- **파일을 못 찾아요.** 상대 경로는 소스 파일이 아니라 **명령을 실행한 폴더**가 기준이에요.
- **`scanner.Err()`을 확인하지 않아요.** `Scan`은 끝까지 읽었을 때도, 오류가 났을 때도 `false`예요. 둘을 구분하려면 꼭 확인하세요.
- **`Scanner`는 한 줄이 64KB를 넘으면 멈춰요.** 긴 줄이 있으면 `scanner.Buffer`로 한도를 늘리세요.

## 연습 문제

문자열을 받아서 줄마다 앞에 번호를 붙여 `io.Writer`에 쓰는 `number(w io.Writer, r io.Reader) error`를 만들고, `os.Stdout`에 출력해 보세요.

<details>
<summary>정답</summary>

```go
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func number(w io.Writer, r io.Reader) error {
	scanner := bufio.NewScanner(r)
	for n := 1; scanner.Scan(); n++ {
		if _, err := fmt.Fprintf(w, "%d %s\n", n, scanner.Text()); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func main() {
	if err := number(os.Stdout, strings.NewReader("사과\n배\n")); err != nil {
		fmt.Println("오류:", err)
	}
}
```

</details>

## 우리 프로젝트에서는

- [level1/main.go](../../level1/main.go)의 핵심이 `io.Copy` 두 번이에요. 가짜 터미널도 `Reader`이자 `Writer`라서 파일처럼 이어져요.
- [level3/record.go](../../level3/record.go)의 `installHooks`는 임시 파일에 다 쓴 다음 `os.Rename`으로 바꿔 놓아요. 다른 창이 반쯤 쓰인 파일을 읽는 일을 막아요.

---

[목차](../README.md) · 다음: [18장. JSON](../18_json/README.md)
