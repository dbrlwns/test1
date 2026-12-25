// 1장. 가장 작은 Go 프로그램.
package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println("안녕, Go!")

	name, year := "Go", 2009
	fmt.Printf("%s는 %d년에 공개됐다.\n", name, year)

	fmt.Println("이 컴퓨터:", runtime.GOOS, runtime.GOARCH)
}
