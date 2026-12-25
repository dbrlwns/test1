// 8장. 메서드와 인터페이스.
package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// ---- 메서드 ----

type counter struct{ n int }

func (c *counter) add()     { c.n++ }      // 원본을 바꾸므로 포인터로 받는다
func (c counter) show() int { return c.n } // 읽기만 한다

// ---- 인터페이스 ----

// sender는 "글을 보낼 수 있는 것"이다. 어떻게 보내는지는 묻지 않는다.
type sender interface {
	send(text string) string
}

type email struct{ address string }

func (e email) send(text string) string { return e.address + "로 메일: " + text }

type sms struct{ number string }

func (s sms) send(text string) string { return s.number + "로 문자: " + text }

func alert(s sender, text string) {
	fmt.Println(s.send(text))
}

// ---- 임베딩 ----

type logger struct{ lines []string }

func (l *logger) log(text string) { l.lines = append(l.lines, text) }

type server struct {
	logger // 이름 없이 넣으면 logger의 메서드를 server의 것처럼 쓴다
	port   int
}

// ---- 표준 인터페이스 ----

type temperature float64

// String이 있으면 fmt가 이 모양으로 출력한다.
func (t temperature) String() string { return fmt.Sprintf("%.1f도", float64(t)) }

// greet는 화면이든 문자열이든, 쓸 수 있는 곳이면 어디든 쓴다.
func greet(w io.Writer) {
	fmt.Fprint(w, "안녕\n")
}

// describe는 안에 든 값의 타입에 따라 다르게 움직인다.
func describe(value any) string {
	switch v := value.(type) {
	case int:
		return fmt.Sprintf("정수, 두 배는 %d", v*2)
	case string:
		return fmt.Sprintf("문자열, 길이는 %d바이트", len(v))
	case fmt.Stringer:
		return "String 메서드가 있는 값: " + v.String()
	default:
		return fmt.Sprintf("모르는 타입 %T", v)
	}
}

func main() {
	fmt.Println("== 메서드")
	var c counter
	c.add()
	c.add()
	fmt.Println(c.show())

	fmt.Println("== 인터페이스")
	for _, s := range []sender{email{"a@example.com"}, sms{"010-0000-0000"}} {
		alert(s, "빌드 끝")
	}

	fmt.Println("== 임베딩")
	s := server{port: 8080}
	s.log("시작") // s.logger.log와 같다
	fmt.Println(s.lines, s.port)

	fmt.Println("== 표준 인터페이스")
	fmt.Println(temperature(36.5))
	greet(os.Stdout)
	var b strings.Builder
	greet(&b)
	fmt.Printf("문자열에 담은 것: %q\n", b.String())

	fmt.Println("== 타입 확인")
	for _, v := range []any{21, "Go", temperature(20), true} {
		fmt.Println(describe(v))
	}
	var value any = "글자"
	n, ok := value.(int) // 확인하며 꺼내기
	fmt.Println(n, ok)
}
