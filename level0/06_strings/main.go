// 6장. 글자와 한글.
package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func main() {
	fmt.Println("== 바이트와 글자")
	word := "Go언어"
	fmt.Println(len(word), utf8.RuneCountInString(word))
	fmt.Println([]byte("언"), word[0], string(word[0]))

	fmt.Println("== 글자를 하나씩")
	for i, r := range word {
		fmt.Printf("%d번째 바이트: %c\n", i, r)
	}

	fmt.Println("== 한글 자르기")
	runes := []rune("안녕하세요")
	fmt.Println(string(runes[:2]))

	fmt.Println("== 자주 쓰는 함수")
	line := "  ls -a -l  "
	line = strings.TrimSpace(line)
	fmt.Println(strings.Fields(line), len(strings.Fields(line)))
	fmt.Println(strings.Split("가,나,다", ","), strings.Join([]string{"a", "b"}, "/"))
	fmt.Println(strings.Contains(line, "-a"), strings.HasPrefix(line, "ls"))
	fmt.Println(strings.ReplaceAll("a-b-c", "-", "+"), strings.Repeat("=", 5))
	key, value, found := strings.Cut("name=민수", "=")
	fmt.Println(key, value, found)

	fmt.Println("== 많이 이어 붙일 때")
	var b strings.Builder
	for i := range 3 {
		fmt.Fprintf(&b, "[%d]", i)
	}
	fmt.Println(b.String())

	fmt.Println("== 여러 줄")
	fmt.Println(`따옴표 "와 \n을
그대로 쓸 수 있다`)
}
