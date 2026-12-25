// 15장. 여러 타입에 통하는 함수와 타입 만들기.
package main

import (
	"cmp"
	"fmt"
	"strings"
)

// ---- 제네릭이 없으면: 타입마다 똑같은 함수를 만들어야 한다 ----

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

// ---- 제네릭 함수 ----

// number는 T 자리에 올 수 있는 타입을 정한다. ~는 그 타입을 바탕으로 만든 것까지 받는다는 뜻이다.
type number interface {
	~int | ~float64
}

func sum[T number](values []T) T {
	var total T // T의 기본값
	for _, v := range values {
		total += v
	}
	return total
}

func largest[T cmp.Ordered](first T, rest ...T) T {
	best := first
	for _, v := range rest {
		if v > best {
			best = v
		}
	}
	return best
}

// convert는 목록의 값을 하나씩 바꾼다. 바뀐 뒤의 타입은 달라도 된다.
func convert[From, To any](values []From, change func(From) To) []To {
	result := make([]To, 0, len(values))
	for _, v := range values {
		result = append(result, change(v))
	}
	return result
}

// ---- 제네릭 타입 ----

// stack은 나중에 넣은 것을 먼저 꺼내는 통이다.
type stack[T any] struct {
	items []T
}

func (s *stack[T]) push(item T) {
	s.items = append(s.items, item)
}

func (s *stack[T]) pop() (item T, ok bool) {
	if len(s.items) == 0 {
		return item, false
	}
	last := len(s.items) - 1
	item = s.items[last]
	s.items = s.items[:last]
	return item, true
}

type won int

func main() {
	fmt.Println("== 타입마다 따로")
	fmt.Println(sumInts([]int{1, 2, 3}), sumFloats([]float64{0.5, 1.5}))

	fmt.Println("== 하나로")
	fmt.Println(sum([]int{1, 2, 3}), sum([]float64{0.5, 1.5}), sum([]won{1000, 500}))
	fmt.Println(largest(3, 9, 4), largest("가", "다", "나"))

	fmt.Println("== 목록 바꾸기")
	fmt.Println(convert([]string{"ls", "cd"}, strings.ToUpper))
	fmt.Println(convert([]string{"ls", "clear"}, func(s string) int { return len(s) }))

	fmt.Println("== 제네릭 타입")
	var words stack[string]
	words.push("첫째")
	words.push("둘째")
	fmt.Println(words.pop())
	fmt.Println(words.pop())
	_, ok := words.pop()
	fmt.Println("더 있나?", ok)
}
