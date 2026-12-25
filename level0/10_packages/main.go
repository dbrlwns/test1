// 10장. 패키지를 나누고 가져다 쓰기.
package main

import (
	"fmt"

	"level0/10_packages/greet"
)

func main() {
	fmt.Println(greet.Hello("민수"))
	fmt.Println(greet.Hello(""))
	fmt.Println(greet.DefaultName)
}
