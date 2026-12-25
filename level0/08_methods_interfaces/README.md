# 8장. 메서드와 인터페이스

구조체에 동작을 붙이고, 서로 다른 것을 같은 방법으로 다루는 법이에요.

```bash
cd ~/Desktop/exGo/level0 && go run ./08_methods_interfaces
```

## 메서드

메서드는 특정 타입에 딸린 함수예요. `func`와 이름 사이에 누구의 것인지 적어요.

```go
func (c *counter) add()     { c.n++ }        // 원본을 바꾸므로 포인터로 받는다
func (c counter) show() int { return c.n }   // 읽기만 한다
```

앞의 `(c *counter)`를 **리시버**라고 해요. `c.add()`로 부르면 `c`가 리시버로 들어가요.

- `*counter`로 받으면 원본을 바꿀 수 있어요.
- `counter`로 받으면 복사본이라 바꿔도 소용없어요.

헷갈리면 포인터로 통일하세요. 한 타입에서는 섞지 않는 게 좋아요. 이 예제는 차이를 보여 주려고 섞은 거예요.

Go에는 클래스와 상속이 없어요. 구조체, 메서드, 인터페이스를 조립해서 써요.

## 인터페이스란?

> **인터페이스 = "이런 일을 할 수 있어야 한다"는 약속**

콘센트를 떠올려 보세요. 콘센트는 꽂는 것이 선풍기인지 충전기인지 몰라요. 플러그 모양만 맞으면 전기를 줘요. 인터페이스가 플러그 모양이에요.

```go
type sender interface {
	send(text string) string
}
```

"`send`라는 메서드가 있으면 누구든 `sender`로 쓸 수 있다"는 뜻이에요.

```go
func alert(s sender, text string) {
	fmt.Println(s.send(text))
}
```

`alert`는 메일인지 문자인지 몰라요. 나중에 메신저를 추가해도 `alert`는 고칠 필요가 없어요. `send`가 있는 새 타입만 만들면 돼요.

### Go만의 특징: 선언하지 않아도 돼요

`email`에는 "나는 sender야"라는 말이 어디에도 없어요. **메서드만 맞으면 저절로 인정돼요.** 그래서 남이 만든 타입도 내 인터페이스에 끼워 쓸 수 있어요.

### 언제 만드나요?

처음부터 만들지 마세요. 종류가 두 가지 이상 생겨서 똑같이 다뤄야 할 때 만들면 돼요. 메서드가 한두 개인 작은 인터페이스가 쓰기 좋아요.

## 자주 만나는 표준 인터페이스

| 인터페이스 | 필요한 메서드 | 뜻 |
|---|---|---|
| `io.Reader` | `Read` | 읽을 수 있는 것. 파일, 네트워크, 키보드 |
| `io.Writer` | `Write` | 쓸 수 있는 것. 파일, 네트워크, 화면 |
| `error` | `Error` | 오류 (9장) |
| `fmt.Stringer` | `String` | 출력할 모양을 스스로 정하는 것 |

`greet(w io.Writer)`는 화면에도, 문자열에도 쓸 수 있어요. 테스트할 때 화면 대신 문자열에 받아서 확인할 수 있으니 편해요.

## 임베딩

```go
type server struct {
	logger // 이름 없이 넣으면 logger의 메서드를 server의 것처럼 쓴다
	port   int
}
```

필드 이름 없이 타입만 적으면, 그 안의 필드와 메서드를 내 것처럼 쓸 수 있어요. 상속과 비슷해 보이지만 "품고 있는 것"이에요.

## any와 타입 확인

`any`는 약속이 하나도 없는 인터페이스라서 **무엇이든 담을 수 있어요.** 대신 꺼내 쓰려면 타입을 확인해야 해요.

```go
	n, ok := value.(int) // 확인하며 꺼내기
```

`ok`가 `false`면 `int`가 아니에요. 두 번째 값을 받지 않고 `value.(int)`만 쓰면, 타입이 틀렸을 때 프로그램이 죽어요. 여러 타입을 한 번에 가리려면 `describe`처럼 `switch v := value.(type)`을 써요.

`any`를 쓰면 컴파일러가 실수를 잡아 주지 못해요. 꼭 필요할 때만 쓰세요.

## 실행 결과

```text
== 메서드
2
== 인터페이스
a@example.com로 메일: 빌드 끝
010-0000-0000로 문자: 빌드 끝
== 임베딩
[시작] 8080
== 표준 인터페이스
36.5도
안녕
문자열에 담은 것: "안녕\n"
== 타입 확인
정수, 두 배는 42
문자열, 길이는 2바이트
String 메서드가 있는 값: 20.0도
모르는 타입 bool
0 false
```

## 자주 하는 실수

**포인터로 받는 메서드는 포인터만 인터페이스에 넣을 수 있어요.** `func (e *email) send(...)`로 바꾸면 `email{...}`은 `sender`가 아니에요. `&email{...}`로 넣어야 해요. `does not implement`라는 오류가 나오면 이걸 먼저 확인하세요.

## 연습 문제

넓이를 돌려주는 `area() float64`를 가진 `shape` 인터페이스를 만들고, 사각형과 원의 넓이를 모두 더하는 함수를 써 보세요.

<details>
<summary>정답</summary>

```go
package main

import (
	"fmt"
	"math"
)

type shape interface{ area() float64 }

type rect struct{ w, h float64 }

func (r rect) area() float64 { return r.w * r.h }

type circle struct{ r float64 }

func (c circle) area() float64 { return math.Pi * c.r * c.r }

func total(shapes ...shape) float64 {
	sum := 0.0
	for _, s := range shapes {
		sum += s.area()
	}
	return sum
}

func main() {
	fmt.Printf("%.2f\n", total(rect{2, 3}, circle{1}))
}
```

</details>

## 우리 프로젝트에서는

- [level2/app.go](../../level2/app.go)의 `readKeys`는 `io.Reader`를 받아요. 지금은 키보드를 넣지만 읽을 수 있는 것이면 무엇이든 돼요.
- [level4/message.go](../../level4/message.go)의 `link`는 `net.Conn`을 임베딩해서 `Close`를 자기 것처럼 써요.
- 1단계의 `io.Copy`가 PTY와 화면을 바로 이을 수 있는 것도, 둘 다 `Reader`와 `Writer`의 약속을 지키기 때문이에요.

---

[목차](../README.md) · 다음: [9장. 오류 처리](../09_errors/README.md)
