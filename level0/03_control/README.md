# 3장. 조건과 반복

상황에 따라 다르게 움직이고, 같은 일을 되풀이하는 방법이에요. `if`, `switch`, `for` 세 가지만 알면 돼요.

```bash
cd ~/Desktop/exGo/level0 && go run ./03_control
```

## if

```go
	if exitCode == 0 {
		fmt.Println("성공")
	} else {
		fmt.Println("실패:", exitCode)
	}
```

조건에 괄호를 쓰지 않아요. 중괄호는 한 줄이어도 꼭 써요. 조건에는 `bool`만 넣을 수 있어서, 숫자가 0인지 보려면 `if n != 0`처럼 직접 비교해요.

조건 앞에 짧은 문장을 하나 넣을 수도 있어요.

```go
	if n, err := strconv.Atoi("24"); err == nil {
		fmt.Println("숫자로 바꿨다:", n)
	}
```

"바꿔 보고, 오류가 없으면"이라는 뜻이에요. 여기서 만든 `n`과 `err`는 이 `if` 안에서만 쓸 수 있어요. Go 코드에서 아주 자주 보는 모양이에요.

## switch

```go
	switch key {
	case "d", "D", "ㅇ": // 여러 값을 한 번에
		return "화면만 닫기"
	case "/":
		return "검색"
	default:
		return "모르는 키"
	}
```

다른 언어와 달리 **맞는 `case` 하나만 실행하고 끝나요.** `break`를 쓸 필요가 없어요.

`switch` 뒤에 아무것도 쓰지 않으면 `if`-`else if`를 길게 늘어놓은 것과 같아요. 위에서부터 처음으로 맞는 조건을 골라요.

## for

반복문은 `for` 하나로 다 해요.

| 모양 | 뜻 |
|---|---|
| `for i := 0; i < 3; i++` | 0, 1, 2를 차례로 |
| `for i := range 3` | 위와 같아요. 더 짧아요 |
| `for 조건` | 조건이 맞는 동안. 다른 언어의 `while`이에요 |
| `for` | 끝없이. 안에서 `break`나 `return`으로 나가요 |
| `for i, v := range 목록` | 목록의 번호와 값을 하나씩 |

번호가 필요 없으면 `for _, v := range 목록`처럼 `_`로 버려요. `_`는 "이 값은 안 쓸게"라는 표시예요.

`range`는 뒤에 오는 것에 따라 꺼내 주는 값이 달라요.

| `range` 뒤 | 꺼내는 값 |
|---|---|
| 슬라이스 | 번호, 값 |
| 맵 | 키, 값. **순서는 매번 달라요** |
| 문자열 | 위치, 글자 (6장) |
| 채널 | 받은 값. 채널이 닫히면 끝나요 (12장) |

## break와 continue

`continue`는 이번 차례를 건너뛰고, `break`는 반복을 끝내요. 반복문이 겹쳐 있으면 `break`는 **안쪽 것만** 끝내요. 바깥까지 끝내려면 바깥 반복문에 이름표를 붙이고 `break search`처럼 써요.

## 실행 결과

```text
== if
실패: 1
숫자로 바꿨다: 24
== switch
화면만 닫기 / 모르는 키
좁다 보통 넓다
== for
0 1 2 
0 1 2 
남은 수: 6
0 왼쪽
1 오른쪽
== break와 continue
1 3 5 7 
찾았다: 2 1
```

## 자주 하는 실수

**`for` 안의 `switch`나 `select`에서 `break`를 쓰면 반복이 안 끝나요.** `break`가 `switch`만 끝내기 때문이에요. 이럴 때 이름표를 쓰거나 함수로 빼서 `return`해요.

## 연습 문제

1부터 15까지 출력하되 3의 배수는 `짝`, 5의 배수는 `쿵`, 둘 다면 `짝쿵`으로 바꿔 보세요.

<details>
<summary>정답</summary>

```go
package main

import "fmt"

func main() {
	for n := 1; n <= 15; n++ {
		switch {
		case n%15 == 0: // 둘 다인 경우를 먼저 확인한다
			fmt.Println("짝쿵")
		case n%3 == 0:
			fmt.Println("짝")
		case n%5 == 0:
			fmt.Println("쿵")
		default:
			fmt.Println(n)
		}
	}
}
```

</details>

## 우리 프로젝트에서는

[level2/app.go](../../level2/app.go)의 `command`가 `switch`로 Ctrl+B 다음에 온 키를 구분해요. [level2/main.go](../../level2/main.go)의 `run`은 끝없이 도는 `for`로 신호를 기다려요.

---

[목차](../README.md) · 다음: [4장. 함수와 클로저](../04_functions/README.md)
