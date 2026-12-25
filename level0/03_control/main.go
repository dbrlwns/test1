// 3장. 조건과 반복.
package main

import (
	"fmt"
	"strconv"
)

func keyName(key string) string {
	switch key {
	case "d", "D", "ㅇ": // 여러 값을 한 번에
		return "화면만 닫기"
	case "/":
		return "검색"
	default:
		return "모르는 키"
	}
}

func windowSize(cols int) string {
	switch { // 조건만 차례로 확인한다
	case cols < 80:
		return "좁다"
	case cols < 160:
		return "보통"
	}
	return "넓다"
}

func main() {
	fmt.Println("== if")
	exitCode := 1
	if exitCode == 0 {
		fmt.Println("성공")
	} else {
		fmt.Println("실패:", exitCode)
	}
	if n, err := strconv.Atoi("24"); err == nil {
		fmt.Println("숫자로 바꿨다:", n)
	}

	fmt.Println("== switch")
	fmt.Println(keyName("ㅇ"), "/", keyName("x"))
	fmt.Println(windowSize(60), windowSize(100), windowSize(200))

	fmt.Println("== for")
	for i := 0; i < 3; i++ {
		fmt.Print(i, " ")
	}
	fmt.Println()
	for i := range 3 { // 위와 같다
		fmt.Print(i, " ")
	}
	fmt.Println()
	left := 100
	for left > 10 { // 조건만 쓰면 while처럼 돈다
		left /= 2
	}
	fmt.Println("남은 수:", left)
	for i, name := range []string{"왼쪽", "오른쪽"} {
		fmt.Println(i, name)
	}

	fmt.Println("== break와 continue")
	for n := 1; ; n++ { // 조건이 없으면 끝없이 돈다
		if n%2 == 0 {
			continue // 다음 반복으로
		}
		if n > 7 {
			break // 반복 끝내기
		}
		fmt.Print(n, " ")
	}
	fmt.Println()

search: // 바깥 반복문에 붙인 이름표
	for y := range 3 {
		for x := range 3 {
			if x*y == 2 {
				fmt.Println("찾았다:", x, y)
				break search
			}
		}
	}
}
