// 7장. 구조체와 포인터.
package main

import "fmt"

// pane은 관련 있는 값을 하나로 묶은 것이다.
type pane struct {
	title string
	width int
	open  bool
}

// widen은 복사본을 받으므로 원본을 바꾸지 못한다.
func widen(p pane) {
	p.width += 10
}

// widenPointer는 주소를 받으므로 원본을 바꾼다.
func widenPointer(p *pane) {
	p.width += 10
}

// newPane은 만들어 둔 pane의 주소를 돌려준다.
func newPane(title string) *pane {
	return &pane{title: title, width: 40, open: true}
}

func main() {
	fmt.Println("== 구조체 만들기")
	left := pane{title: "왼쪽", width: 40} // 적지 않은 open은 false다
	left.open = true
	fmt.Println(left.title, left.width)
	fmt.Printf("%+v\n", left)

	fmt.Println("== 대입하면 복사된다")
	other := left
	other.title = "복사본"
	fmt.Println(left.title, other.title)

	fmt.Println("== 주소와 값")
	n := 10
	address := &n  // n이 있는 곳의 주소
	*address = 20  // 그 주소에 있는 값을 바꾼다
	fmt.Println(n) // n이 바뀌었다

	fmt.Println("== 함수에 넘기기")
	widen(left)
	fmt.Println("복사본을 넘긴 뒤:", left.width)
	widenPointer(&left)
	fmt.Println("주소를 넘긴 뒤:", left.width)

	fmt.Println("== 만들어 주는 함수")
	right := newPane("오른쪽")
	right.width = 50 // (*right).width라고 쓰지 않아도 된다
	fmt.Println(right.title, right.width)

	fmt.Println("== 아무것도 가리키지 않는 포인터")
	var empty *pane
	if empty == nil {
		fmt.Println("아직 칸이 없다")
	}

	fmt.Println("== 구조체 목록 고치기")
	panes := []pane{{title: "가", width: 1}, {title: "나", width: 2}}
	for _, p := range panes {
		p.width *= 100 // p는 복사본이라 소용없다
	}
	fmt.Println(panes)
	for i := range panes {
		panes[i].width *= 100
	}
	fmt.Println(panes)
}
