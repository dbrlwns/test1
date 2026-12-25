// 2장. 변수, 상수, 타입.
package main

import (
	"fmt"
	"strconv"
)

const appName = "multiterm" // 상수: 한번 정하면 바뀌지 않는다

// color는 int를 바탕으로 새로 만든 타입이다.
type color int

const (
	red   color = iota // 0
	green              // 1
	blue               // 2
)

func main() {
	fmt.Println("== 변수 만들기")
	var width int = 80
	var height = 24 // 값을 보고 int로 정한다
	title := "터미널"  // 함수 안에서는 보통 이렇게 쓴다
	fmt.Println(width, height, title, appName)

	left, right := "왼쪽", "오른쪽"
	left, right = right, left // 값 서로 바꾸기
	fmt.Println(left, right)

	fmt.Println("== 기본값")
	var n int
	var s string
	var ok bool
	var p *int
	fmt.Printf("%d %q %t %v\n", n, s, ok, p)

	fmt.Println("== 숫자 계산과 형 변환")
	total, count := 10, 4
	fmt.Println(total/count, total%count) // 정수끼리 나누면 소수점 아래를 버린다
	fmt.Println(float64(total) / float64(count))
	fmt.Println(uint8(total * 30)) // uint8은 255까지라서 300이 넘친다

	fmt.Println("== 문자열과 숫자")
	fmt.Println(strconv.Itoa(80) + "열")
	rows, err := strconv.Atoi("24")
	fmt.Println(rows+1, err)
	_, err = strconv.Atoi("스물넷")
	fmt.Println(err)

	fmt.Println("== iota")
	fmt.Println(red, green, blue)
}
