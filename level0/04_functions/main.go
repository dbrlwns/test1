// 4장. 함수, 클로저, defer.
package main

import (
	"errors"
	"fmt"
)

// divide는 결과와 오류를 함께 돌려준다.
func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("0으로 나눌 수 없다")
	}
	return a / b, nil
}

// sum은 숫자를 몇 개든 받는다. 안에서는 슬라이스로 보인다.
func sum(numbers ...int) int {
	total := 0
	for _, n := range numbers {
		total += n
	}
	return total
}

// apply는 함수를 값으로 받아서 하나씩 실행한다.
func apply(numbers []int, change func(int) int) []int {
	var result []int
	for _, n := range numbers {
		result = append(result, change(n))
	}
	return result
}

// newCounter는 부를 때마다 1씩 커지는 함수를 만들어 돌려준다.
func newCounter() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}

func cleanup() {
	fmt.Println("시작")
	defer fmt.Println("정리 1")
	defer fmt.Println("정리 2")
	fmt.Println("끝")
}

func main() {
	fmt.Println("== 값 여러 개 돌려주기")
	result, err := divide(7, 2)
	fmt.Println(result, err)
	_, err = divide(7, 0)
	fmt.Println(err)

	fmt.Println("== 가변 인자")
	fmt.Println(sum(), sum(1, 2, 3))
	numbers := []int{10, 20}
	fmt.Println(sum(numbers...)) // 슬라이스를 풀어서 넣는다

	fmt.Println("== 함수도 값이다")
	double := func(n int) int { return n * 2 }
	fmt.Println(apply([]int{1, 2, 3}, double))

	fmt.Println("== 클로저")
	a, b := newCounter(), newCounter()
	fmt.Println(a(), a(), a())
	fmt.Println(b())

	fmt.Println("== 클로저는 변수를 함께 쓴다")
	price := 1000
	show := func() { fmt.Println("가격:", price) }
	show()
	price = 1500
	show()

	fmt.Println("== defer")
	cleanup()
}
