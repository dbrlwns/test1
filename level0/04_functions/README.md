# 4장. 함수와 클로저

함수를 만들고, 함수를 값처럼 다루는 방법이에요. 뒷부분의 클로저는 고루틴과 웹 서버에서 계속 나오니 천천히 읽어 보세요.

```bash
cd ~/Desktop/exGo/level0 && go run ./04_functions
```

## 함수의 모양

```go
func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("0으로 나눌 수 없다")
	}
	return a / b, nil
}
```

`func 이름(받는 값) (돌려주는 값)` 순서예요. 타입은 이름 **뒤에** 써요. `a, b int`는 둘 다 `int`라는 뜻이에요.

값을 여러 개 돌려줄 수 있어요. Go는 이걸로 오류를 다뤄요. 결과와 오류를 같이 돌려주고, 문제가 없으면 오류 자리에 `nil`을 넣어요 (9장).

`sum(numbers ...int)`처럼 `...`을 쓰면 값을 몇 개든 받아요. 반대로 슬라이스를 풀어서 넣을 때는 `sum(numbers...)`처럼 뒤에 붙여요.

## 함수도 값이에요

함수를 변수에 넣거나, 다른 함수에 넘기거나, 돌려받을 수 있어요.

```go
	double := func(n int) int { return n * 2 }
	fmt.Println(apply([]int{1, 2, 3}, double))
```

`double`은 이름 없는 함수를 담은 변수예요. `apply`는 "숫자마다 무엇을 할지"를 함수로 받아요. 도는 방법은 `apply`가, 할 일은 부르는 쪽이 정하는 거예요.

## 클로저란?

> **클로저 = 함수 + 그 함수가 쓰는 바깥 변수**

가방을 멘 함수라고 생각하면 쉬워요. 함수가 만들어질 때, 자기가 쓰는 바깥 변수를 가방에 넣어 갖고 다녀요.

```go
func newCounter() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}
```

`newCounter`는 숫자가 아니라 **함수를 돌려줘요.** 안쪽 함수는 자기 것이 아닌 `n`을 써요.

보통 함수 안에서 만든 변수는 함수가 끝나면 사라져요. 그런데 `n`은 사라지지 않아요. 돌려준 함수가 아직 `n`을 쓰고 있어서, Go가 남겨 두거든요.

### 한 단계씩 따라가기

```go
	a, b := newCounter(), newCounter()
	fmt.Println(a(), a(), a())
	fmt.Println(b())
```

| 실행 | `a`의 가방 | `b`의 가방 | 돌려준 값 |
|---|---|---|---|
| `newCounter()` 두 번 | n = 0 | n = 0 | |
| `a()` | n = 1 | n = 0 | 1 |
| `a()` | n = 2 | n = 0 | 2 |
| `a()` | n = 3 | n = 0 | 3 |
| `b()` | n = 3 | n = 1 | 1 |

`newCounter`를 부를 때마다 `n`이 새로 만들어져요. 그래서 `a`와 `b`는 서로 다른 가방을 메고 있고, 서로 영향을 주지 않아요.

### 복사가 아니라 함께 쓰는 거예요

```go
	price := 1000
	show := func() { fmt.Println("가격:", price) }
	show()
	price = 1500
	show()
```

두 번째 `show()`는 1500을 출력해요. 함수가 만들어질 때의 값 1000을 베껴 둔 게 아니라, **변수 `price` 자체**를 보고 있기 때문이에요. 바깥에서 바꾸면 안에서도 바뀌고, 안에서 바꾸면 바깥도 바뀌어요.

### 언제 쓰나요?

| 상황 | 예 |
|---|---|
| 상태를 숨기고 싶을 때 | 위의 카운터. 밖에서 `n`을 직접 만질 방법이 없어요 |
| "나중에 이걸 해 줘"라고 맡길 때 | 버튼을 누르면 실행할 함수, 웹 요청이 오면 실행할 함수 |
| 고루틴에 일을 시킬 때 | `go func() { ... }()` 안에서 바깥 변수를 써요 (11장) |
| 같은 준비를 여러 번 할 때 | 긴 코드를 짧은 함수로 묶어 그 자리에서만 써요 |

여러 고루틴이 같은 바깥 변수를 바꾸면 문제가 생겨요. 이건 13장에서 다뤄요.

## defer

`defer`는 "이 함수가 끝날 때 실행해 줘"라는 예약이에요. 중간에 `return`을 만나도 실행돼요.

```go
	defer fmt.Println("정리 1")
	defer fmt.Println("정리 2")
```

여러 개면 **나중에 예약한 것부터** 거꾸로 실행돼요. 접시를 쌓았다가 위에서부터 치우는 것과 같아요. 파일을 연 다음 줄에 바로 `defer file.Close()`를 써 두면 닫는 걸 잊지 않아요.

## 실행 결과

```text
== 값 여러 개 돌려주기
3 <nil>
0으로 나눌 수 없다
== 가변 인자
0 6
30
== 함수도 값이다
[2 4 6]
== 클로저
1 2 3
1
== 클로저는 변수를 함께 쓴다
가격: 1000
가격: 1500
== defer
시작
끝
정리 2
정리 1
```

## 자주 하는 실수

**`defer`를 반복문 안에 쓰면 반복이 끝날 때가 아니라 함수가 끝날 때 실행돼요.** 파일 천 개를 열면 천 개가 열린 채로 남아요. 반복문 안의 일을 함수로 빼면 돼요.

**`defer f(x)`의 `x`는 예약할 때의 값이에요.** 끝날 때의 값이 필요하면 `defer func() { f(x) }()`처럼 클로저로 감싸요.

## 연습 문제

처음 금액을 받아 통장 함수를 만드는 `newAccount`를 써 보세요. `deposit := newAccount(1000)` 다음에 `deposit(500)`은 1500을, `deposit(200)`은 1700을 돌려줘야 해요.

<details>
<summary>정답</summary>

```go
package main

import "fmt"

func newAccount(balance int) func(int) int {
	return func(amount int) int {
		balance += amount // 받은 값도 가방에 들어간다
		return balance
	}
}

func main() {
	deposit := newAccount(1000)
	fmt.Println(deposit(500), deposit(200))
}
```

</details>

## 우리 프로젝트에서는

[level4/server.go](../../level4/server.go)의 `goodbye`와 `draw`가 클로저예요. 둘 다 바깥에 있는 `client`를 함께 쓰고, `goodbye`가 `client`를 비우면 `draw`에서도 비어 있어요.

[level2/main.go](../../level2/main.go)는 `defer`로 터미널 설정을 되돌려요. 어디서 끝나든 터미널이 망가진 채로 남지 않아요.

---

[목차](../README.md) · 다음: [5장. 슬라이스와 맵](../05_slices_maps/README.md)
