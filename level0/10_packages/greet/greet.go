// Package greet는 인사말을 만든다.
package greet

import "fmt"

// DefaultName은 이름을 모를 때 쓴다.
const DefaultName = "손님"

// Hello는 인사말을 만든다. 대문자로 시작해서 밖에서 쓸 수 있다.
func Hello(name string) string {
	if name == "" {
		name = DefaultName
	}
	return fmt.Sprintf("%s, %s", name, ending())
}
