# 9장. 오류 처리

문제가 생겼을 때 알리고, 원인을 찾는 방법이에요.

```bash
cd ~/Desktop/exGo/level0 && go run ./09_errors
```

## 오류는 그냥 값이에요

다른 언어는 오류가 나면 하던 일을 멈추고 `catch`로 뛰어가요. Go는 그러지 않아요. 함수가 **결과와 함께 오류를 돌려주고**, 부른 쪽이 확인해요.

```go
	port, err := readPort(text)
	if err != nil {
		return 0, fmt.Errorf("설정을 읽지 못했다: %w", err)
	}
```

`err`가 `nil`이면 성공이에요. `if err != nil`을 자주 써야 해서 번거롭지만, 어디서 실패할 수 있는지가 코드에 다 보여요.

## 오류를 받았을 때 할 일

셋 중 하나만 하세요.

| 할 일 | 언제 |
|---|---|
| 설명을 붙여 위로 돌려주기 | 여기서 해결할 수 없을 때. 대부분 이거예요 |
| 해결하고 계속하기 | 기본값을 쓰거나 다시 해 볼 수 있을 때 |
| 출력하고 끝내기 | `main`처럼 더 돌려줄 곳이 없을 때 |

출력도 하고 돌려주기도 하면 같은 오류가 여러 번 찍혀요.

## 감싸기: %w

오류에 설명을 덧붙이면 어디서 난 오류인지 알 수 있어요. 양파 껍질처럼 한 겹씩 감싸요.

```
설정을 읽지 못했다: 숫자가 아니다: strconv.Atoi: parsing "팔공": invalid syntax
└ loadConfig        └ readPort     └ strconv.Atoi
```

`%w`로 감싸면 안에 있는 원래 오류를 나중에 꺼낼 수 있어요. `%v`로 쓰면 글자만 남고 꺼낼 수 없어요.

## 어떤 오류인지 알아내기

| 도구 | 묻는 것 | 예 |
|---|---|---|
| `errors.Is(err, 오류)` | 안에 **바로 이 오류**가 있나? | 파일이 없는 건지 확인 |
| `errors.As(err, &변수)` | 안에 **이 종류의 오류**가 있나? 있으면 꺼내 줘 | 자세한 내용이 필요할 때 |

```go
	fmt.Println(err == errEmpty, errors.Is(err, errEmpty)) // 감싸져 있어도 Is는 찾는다
```

`==`는 가장 바깥 껍질만 봐서 `false`예요. `errors.Is`는 껍질을 하나씩 벗기며 찾아서 `true`예요. 오류 메시지의 글자를 비교하지 마세요. 문구가 바뀌면 깨져요.

## panic과 recover

`panic`은 "더는 진행할 수 없다"며 프로그램을 멈추는 거예요. 슬라이스 범위를 벗어나거나 `nil` 포인터를 쓰면 저절로 나요.

`recover`는 `defer` 안에서 `panic`을 붙잡아요. 이때 `defer`가 돌려줄 값 `err`를 바꿀 수 있는 건, 함수의 결과에 `(err error)`처럼 이름을 붙였기 때문이에요.

| 상황 | 쓸 것 |
|---|---|
| 파일이 없다, 입력이 틀렸다, 네트워크가 끊겼다 | `error` |
| 코드를 잘못 짰다 | `panic`이 나게 두고 코드를 고쳐요 |

`recover`로 모든 문제를 덮지 마세요. 잘못된 상태로 계속 돌게 돼요.

## 실행 결과

```text
== 오류 확인하기
포트: 8080
오류: 설정을 읽지 못했다: 값이 비어 있다
오류: 설정을 읽지 못했다: 숫자가 아니다: strconv.Atoi: parsing "팔공": invalid syntax
오류: 설정을 읽지 못했다: 포트 99999는 1~65535가 아니다
== 어떤 오류인지 알아내기
false true
범위를 벗어난 포트: 99999
true
== panic과 recover
멈출 뻔했다: runtime error: index out of range [5] with length 3
프로그램은 계속된다
```

## 자주 하는 실수

**`_`로 오류를 버리면 나중에 엉뚱한 곳에서 터져요.** 파일을 못 열었는데 계속 진행하면 "내용이 비었다"처럼 원인과 먼 증상만 보여요.

## 연습 문제

나이를 문자열로 받아 `int`로 바꾸는 `parseAge`를 만드세요. 숫자가 아니거나 0보다 작으면 오류를 돌려주고, 0보다 작은 경우는 `errors.Is`로 구분할 수 있게 해 보세요.

<details>
<summary>정답</summary>

```go
package main

import (
	"errors"
	"fmt"
	"strconv"
)

var errNegative = errors.New("나이는 0보다 작을 수 없다")

func parseAge(text string) (int, error) {
	age, err := strconv.Atoi(text)
	if err != nil {
		return 0, fmt.Errorf("나이를 읽지 못했다: %w", err)
	}
	if age < 0 {
		return 0, errNegative
	}
	return age, nil
}

func main() {
	for _, text := range []string{"20", "-3", "스물"} {
		age, err := parseAge(text)
		fmt.Println(age, err, errors.Is(err, errNegative))
	}
}
```

</details>

## 우리 프로젝트에서는

- [level1/main.go](../../level1/main.go)는 `errors.As`로 셸의 종료 코드를 꺼내서 그대로 이어받아요. 리눅스에서 셸이 끝날 때 나는 `EIO`는 `errors.Is`로 골라내 정상으로 봐요.
- `main`은 `run`이 돌려준 오류를 출력하는 일만 해요. 중간 함수들은 출력하지 않고 위로 돌려줘요.

---

[목차](../README.md) · 다음: [10장. 패키지와 모듈](../10_packages/README.md)
