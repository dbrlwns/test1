# 15장. 제네릭

타입만 다르고 하는 일은 같은 코드를 한 번만 쓰는 방법이에요.

```bash
cd ~/Desktop/exGo/level0 && go run ./15_generics
```

## 어떤 문제를 푸나요?

숫자를 모두 더하는 함수를 만들었어요. 그런데 `int`용으로 만들면 `float64`는 못 넣어요. 그래서 하나 더 만들어요.

```go
func sumInts(values []int) int {
	total := 0
	for _, v := range values {
		total += v
	}
	return total
}

func sumFloats(values []float64) float64 {
	total := 0.0
	for _, v := range values {
		total += v
	}
	return total
}
```

타입 말고는 똑같아요. 타입이 늘 때마다 베껴야 하고, 버그를 고칠 때도 전부 찾아 고쳐야 해요.

## 제네릭이란?

> **제네릭 = 타입 자리를 빈칸으로 남겨 두고, 쓸 때 채우는 것**

붕어빵 틀과 같아요. 틀은 하나인데 팥을 넣으면 팥 붕어빵, 크림을 넣으면 크림 붕어빵이 나와요.

```go
func sum[T number](values []T) T {
	var total T // T의 기본값
	for _, v := range values {
		total += v
	}
	return total
}
```

읽는 순서대로 풀면 이래요.

| 부분 | 뜻 |
|---|---|
| `sum` | 함수 이름 |
| `[T number]` | 빈칸의 이름은 `T`이고, `number`에 맞는 타입만 채울 수 있어요 |
| `(values []T)` | T의 목록을 받아요 |
| `T` | T 하나를 돌려줘요 |

### 부르면 무슨 일이 생기나요?

| 부른 코드 | 채워진 T | 이렇게 된 셈 |
|---|---|---|
| `sum([]int{1, 2, 3})` | `int` | `func sum(values []int) int` |
| `sum([]float64{0.5, 1.5})` | `float64` | `func sum(values []float64) float64` |

넣은 값을 보고 **Go가 알아서 채워요.** 알아낼 수 없을 때만 `sum[int](...)`처럼 직접 적어요.

빈칸은 **빌드할 때** 채워져요. 그래서 문자열 목록을 넣는 실수는 실행하기 전에 오류로 나와요.

## 제약: 빈칸에 뭐가 올 수 있나

```go
type number interface {
	~int | ~float64
}
```

모든 타입을 다 더할 수 있는 건 아니에요. 그래서 "이런 타입만"이라고 조건을 걸어요. 이걸 **제약**이라고 해요. `|`는 "또는"이에요.

`~int`의 `~`는 `int`를 바탕으로 만든 타입까지 받는다는 뜻이에요. `type won int`로 만든 `won`도 들어갈 수 있어요. `~`가 없으면 딱 `int`만 돼요.

| 제약 | 채울 수 있는 타입 | 할 수 있는 일 |
|---|---|---|
| `any` | 전부 | 담기, 넘기기. 계산이나 비교는 못 해요 |
| `comparable` | `==`로 비교할 수 있는 것 | 같은지 비교, 맵의 키 |
| `cmp.Ordered` | 숫자, 문자열 | 크기 비교 |
| 직접 만든 것 | 적은 것만 | 모두가 할 수 있는 일 |

제약이 느슨할수록 많은 타입을 받지만, 안에서 할 수 있는 일은 줄어요.

## 빈칸이 두 개일 때

```go
func convert[From, To any](values []From, change func(From) To) []To {
```

`From` 목록을 받아 `To` 목록을 돌려줘요. 문자열을 넣어 길이(`int`)를 받으면 `From`은 `string`, `To`는 `int`가 돼요. `change`에는 4장의 함수 값이 들어가요.

## 제네릭 타입

구조체에도 빈칸을 둘 수 있어요.

```go
type stack[T any] struct {
	items []T
}
```

쓸 때는 `stack[string]`처럼 채워요. `stack[string]`에 숫자를 넣으면 빌드할 때 막아 줘요. 꺼낼 때도 이미 `string`이라 타입을 확인할 필요가 없어요. `any`로 만들었다면 꺼낼 때마다 8장의 타입 확인을 해야 해요.

## 인터페이스와 뭐가 다른가요?

| | 인터페이스 | 제네릭 |
|---|---|---|
| 묻는 것 | 무엇을 **할 수 있나** | 어떤 **타입인가** |
| 어울리는 일 | 종류마다 다르게 움직일 때 | 종류가 달라도 똑같이 할 때 |
| 섞어 담기 | 메일과 문자를 한 목록에 담아요 | 한 번 채우면 그 타입만 담아요 |
| 예 | `io.Writer`, `sender` | `slices.Sort`, `stack[T]` |

## 언제 쓰나요?

- 목록, 맵, 통처럼 **무엇을 담든 방법이 같은 것**을 만들 때
- 타입만 바꿔 **똑같은 함수를 세 번째 베끼고 있을 때**

처음부터 제네릭으로 쓰지 마세요. 한 타입으로 먼저 만들고, 정말 필요해지면 바꾸는 게 쉬워요. 그리고 `slices`와 `maps` 패키지에 이미 있는지 먼저 찾아보세요. 정렬, 찾기, 복사는 다 있어요.

## 실행 결과

```text
== 타입마다 따로
6 2
== 하나로
6 2 1500
9 다
== 목록 바꾸기
[LS CD]
[2 5]
== 제네릭 타입
둘째 true
첫째 true
더 있나? false
```

## 자주 하는 실수

**`any`로 해 놓고 계산하려고 해요.** `[T any]`에서 `a + b`를 쓰면 오류가 나요. 더할 수 없는 타입도 올 수 있기 때문이에요. 필요한 만큼 제약을 거세요.

## 연습 문제

조건에 맞는 값만 남기는 `filter`를 만들어 보세요. `filter([]int{1, 2, 3, 4}, func(n int) bool { return n%2 == 0 })`은 `[2 4]`를 돌려줘야 해요.

<details>
<summary>정답</summary>

```go
package main

import "fmt"

func filter[T any](values []T, keep func(T) bool) []T {
	var result []T
	for _, v := range values {
		if keep(v) {
			result = append(result, v)
		}
	}
	return result
}

func main() {
	fmt.Println(filter([]int{1, 2, 3, 4}, func(n int) bool { return n%2 == 0 }))
	fmt.Println(filter([]string{"가", "", "나"}, func(s string) bool { return s != "" }))
}
```

</details>

## 우리 프로젝트에서는

직접 만든 제네릭은 없지만, 가져다 쓰는 곳은 있어요. [level2/app.go](../../level2/app.go)의 `slices.Index(a.panes, p)`는 칸 목록에서도, 숫자 목록에서도 쓸 수 있는 제네릭 함수예요. 만들지 않고 쓰기만 하는 경우가 훨씬 많아요.

---

[목차](../README.md) · 다음: [16장. 테스트](../16_testing/README.md)
