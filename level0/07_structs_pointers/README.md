# 7장. 구조체와 포인터

관련 있는 값을 하나로 묶고, 복사하지 않고 함께 쓰는 방법이에요.

```bash
cd ~/Desktop/exGo/level0 && go run ./07_structs_pointers
```

## 구조체

```go
type pane struct {
	title string
	width int
	open  bool
}
```

칸 하나를 나타내려면 제목, 너비, 열림 여부가 필요해요. 변수 세 개로 따로 두는 대신 `pane` 하나로 묶은 거예요. 안에 있는 값 하나하나를 **필드**라고 해요.

```go
	left := pane{title: "왼쪽", width: 40} // 적지 않은 open은 false다
```

필드는 `left.title`처럼 점을 찍어 써요. 적지 않은 필드에는 기본값이 들어가요.

## 포인터란?

> **포인터 = 값이 있는 곳의 주소**

집에 비유하면, 값은 집이고 포인터는 집 주소를 적은 쪽지예요. 쪽지를 베껴서 여러 사람에게 줘도 집은 하나뿐이에요. 누가 찾아가서 벽을 칠하면 모두에게 칠해진 집이 보여요.

| 표시 | 읽는 법 | 하는 일 |
|---|---|---|
| `&n` | n의 주소 | 쪽지에 주소를 적어요 |
| `*address` | 그 주소에 있는 값 | 쪽지를 보고 집에 찾아가요 |
| `*pane` (타입 자리) | pane의 주소를 담는 타입 | "이건 쪽지예요"라는 표시 |

```
n        [ 10 ]  ← 0x1000번지
           ↑
address  [ 0x1000 ]

*address = 20 을 실행하면 0x1000번지에 있는 n이 20이 된다
```

### 왜 필요한가요?

**Go는 값을 넘길 때 항상 복사하기 때문이에요.** 변수에 대입할 때도, 함수에 넘길 때도 복사본이 생겨요.

```go
func widen(p pane) {
	p.width += 10
}

// widenPointer는 주소를 받으므로 원본을 바꾼다.
func widenPointer(p *pane) {
	p.width += 10
}
```

| 부르는 방법 | 함수가 받는 것 | 원본 |
|---|---|---|
| `widen(left)` | 집을 통째로 복사한 것 | 안 바뀜 |
| `widenPointer(&left)` | 주소를 적은 쪽지 | 바뀜 |

구조체 포인터는 `p.width`처럼 그냥 점을 찍으면 돼요. Go가 알아서 주소를 따라가요.

### 언제 포인터를 쓰나요?

| 상황 | 선택 |
|---|---|
| 함수가 원본을 바꿔야 할 때 | 포인터 |
| 여러 곳에서 같은 하나를 함께 봐야 할 때 | 포인터 |
| 구조체가 클 때 | 포인터. 복사하는 비용이 줄어요 |
| 작고 바꾸지 않는 값 | 그냥 값 |

슬라이스와 맵은 안에 이미 주소가 들어 있어요. 그래서 내용을 바꾸려고 포인터로 넘길 필요는 없어요.

### nil

아직 아무것도 가리키지 않는 포인터는 `nil`이에요. `nil`인 채로 필드를 쓰면 `nil pointer dereference`라며 프로그램이 죽어요. 비어 있을 수 있는 포인터는 쓰기 전에 `if p != nil`로 확인하세요.

## 만들어 주는 함수

```go
func newPane(title string) *pane {
	return &pane{title: title, width: 40, open: true}
}
```

준비할 게 있는 구조체는 `new이름` 함수로 만드는 게 관습이에요. 함수 안에서 만든 값의 주소를 돌려줘도 안전해요. 누군가 쓰고 있으면 Go가 남겨 두니까요. 4장의 클로저에서 본 것과 같은 원리예요.

## 실행 결과

```text
== 구조체 만들기
왼쪽 40
{title:왼쪽 width:40 open:true}
== 대입하면 복사된다
왼쪽 복사본
== 주소와 값
20
== 함수에 넘기기
복사본을 넘긴 뒤: 40
주소를 넘긴 뒤: 50
== 만들어 주는 함수
오른쪽 50
== 아무것도 가리키지 않는 포인터
아직 칸이 없다
== 구조체 목록 고치기
[{가 1 false} {나 2 false}]
[{가 100 false} {나 200 false}]
```

## 자주 하는 실수

**`for _, p := range panes`에서 `p`를 바꿔도 목록은 그대로예요.** `p`는 복사본이거든요. `panes[i]`로 직접 고치거나, 처음부터 `[]*pane`으로 만드세요.

## 연습 문제

`x`, `y` 필드가 있는 `point`를 만들고, 두 점의 위치를 서로 바꾸는 `swap(a, b *point)`를 써 보세요.

<details>
<summary>정답</summary>

```go
package main

import "fmt"

type point struct{ x, y int }

func swap(a, b *point) {
	*a, *b = *b, *a // 주소에 있는 값끼리 바꾼다
}

func main() {
	p, q := point{1, 2}, point{3, 4}
	swap(&p, &q)
	fmt.Println(p, q)
}
```

</details>

## 우리 프로젝트에서는

[level2/app.go](../../level2/app.go)의 `panes`는 `[]*pane`이에요. 셸 출력을 읽는 고루틴과 화면을 그리는 고루틴이 **같은 칸**을 봐야 하기 때문이에요. 복사본이었다면 출력을 적어도 화면에는 안 나와요.

---

[목차](../README.md) · 다음: [8장. 메서드와 인터페이스](../08_methods_interfaces/README.md)
