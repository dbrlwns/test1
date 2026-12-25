// 16장. 테스트할 함수. level2의 split과 같다.
package main

import "fmt"

// split은 창 너비를 n칸으로 나눈다. 칸과 칸 사이에는 구분선이 한 열씩 들어간다.
func split(cols, n int) []int {
	widths := make([]int, n)
	usable := cols - (n - 1)
	for i := range widths {
		widths[i] = usable / n
		if i < usable%n {
			widths[i]++
		}
	}
	return widths
}

func main() {
	fmt.Println(split(80, 2))
}
