# 2장. 변수와 타입

값에 이름을 붙이는 방법과, 값의 종류인 타입을 알아봐요.

```bash
cd ~/Desktop/exGo/level0 && go run ./02_variables
```

## 변수를 만드는 세 가지 방법

```go
	var width int = 80
	var height = 24 // 값을 보고 int로 정한다
	title := "터미널"  // 함수 안에서는 보통 이렇게 쓴다
```

| 방법 | 언제 쓰나 |
|---|---|
| `이름 := 값` | 함수 안에서 거의 항상 |
| `var 이름 타입` | 값은 나중에 넣고 자리만 만들 때 |
| `var 이름 = 값` | 함수 밖에서 만들 때. `:=`는 함수 안에서만 쓸 수 있어요 |

`:=`는 **새로 만들기**, `=`는 **이미 있는 변수에 넣기**예요.

Go의 변수는 타입이 정해지면 바뀌지 않아요. 숫자를 넣은 변수에 문자열을 넣으면 빌드할 때 오류가 나요.

## 자주 쓰는 타입

| 타입 | 담는 것 |
|---|---|
| `int` | 정수. 보통 이걸 써요 |
| `float64` | 소수 |
| `string` | 문자열 |
| `bool` | `true` 또는 `false` |
| `byte` | 0~255. 파일이나 통신의 데이터 한 조각. `uint8`과 같아요 |
| `rune` | 글자 하나 (6장) |
| `error` | 오류 (9장) |

## 기본값

값을 넣지 않은 변수에는 정해진 기본값이 들어가요. 쓰레기 값이 들어 있는 일은 없어요.

| 타입 | 기본값 |
|---|---|
| 숫자 | `0` |
| `string` | `""` (빈 문자열) |
| `bool` | `false` |
| 포인터, 슬라이스, 맵, 채널, 함수, 인터페이스 | `nil` (아무것도 없음) |

그래서 Go 코드는 "기본값이 곧 쓸 만한 상태"가 되도록 만드는 일이 많아요.

## 형 변환은 직접 해요

```go
	total, count := 10, 4
	fmt.Println(total/count, total%count) // 정수끼리 나누면 소수점 아래를 버린다
	fmt.Println(float64(total) / float64(count))
```

`int`와 `float64`는 바로 섞어 계산할 수 없어요. `float64(total)`처럼 직접 바꿔야 해요. 번거롭지만, 모르는 사이에 값이 바뀌는 일이 없어요.

작은 타입에 큰 수를 넣으면 **오류 없이 넘쳐요.** `uint8`은 255까지만 담을 수 있어서 300을 넣으면 300 - 256 = 44가 돼요.

문자열과 숫자는 `strconv`로 바꿔요. `Atoi`는 문자열을 숫자로, `Itoa`는 숫자를 문자열로 바꿔요.

## 상수와 iota

`const`로 만든 값은 바꿀 수 없어요. `iota`는 상수에 0부터 차례로 번호를 붙여 줘요.

```go
const (
	red   color = iota // 0
	green              // 1
	blue               // 2
)
```

`type color int`는 `int`를 바탕으로 새 타입을 만든 거예요. 이렇게 하면 `color`가 필요한 자리에 다른 `int` 변수를 넣는 실수를 막아 줘요.

## 실행 결과

```text
== 변수 만들기
80 24 터미널 multiterm
오른쪽 왼쪽
== 기본값
0 "" false <nil>
== 숫자 계산과 형 변환
2 2
2.5
44
== 문자열과 숫자
80열
25 <nil>
strconv.Atoi: parsing "스물넷": invalid syntax
== iota
0 1 2
```

## 자주 하는 실수

**안쪽에서 `:=`를 쓰면 새 변수가 생겨요.** 바깥 변수는 그대로예요.

```go
	count := 1
	if true {
		count := 2 // 새로 만든 다른 변수
		fmt.Println(count) // 2
	}
	fmt.Println(count) // 1
```

바깥 변수를 바꾸려면 `:`를 빼고 `count = 2`로 써요.

## 연습 문제

초 단위의 시간 `3725`를 `1시간 2분 5초`로 출력해 보세요. `/`와 `%`만 있으면 돼요.

<details>
<summary>정답</summary>

```go
package main

import "fmt"

func main() {
	total := 3725
	fmt.Printf("%d시간 %d분 %d초\n", total/3600, total%3600/60, total%60)
}
```

</details>

## 우리 프로젝트에서는

[level2/app.go](../../level2/app.go)의 `split`이 창 너비를 나눌 때 `/`와 `%`를 같이 써요. 80열을 둘로 나누고 남는 한 열을 첫 칸에 주는 계산이에요.

---

[목차](../README.md) · 다음: [3장. 조건과 반복](../03_control/README.md)
