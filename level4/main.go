// 창을 닫아도 작업이 계속되는 작은 다중 터미널. 두 개의 프로그램으로 나뉘어 돌아간다.
//
//	client.go   화면 담당: 키 입력을 서버에 보내고, 서버가 보낸 그림을 보여 준다
//	server.go   서버: 뒤에서 계속 돌면서 셸들을 갖고 있다
//	message.go  둘이 주고받는 내용
//
// 서버 안에서 일하는 부분은 3단계와 같다.
//
//	app.go      키 입력을 칸에 나눠 주고, 칸들을 한 화면으로 합쳐 그린다
//	pane.go     칸 하나: 셸 + 가짜 터미널 + 화면 표
//	record.go   명령의 시작과 끝을 알아내고 출력을 잘라 낸다 (hooks.zsh와 짝)
//	history.go  SQLite에 저장하고 찾는다
//	search.go   검색 화면
package main

import (
	"fmt"
	"os"
)

func main() {
	var err error
	if len(os.Args) == 4 && os.Args[1] == "server" { // 화면 담당이 서버를 띄울 때만 쓴다.
		err = runServer(os.Args[2], os.Args[3])
	} else {
		err = runClient()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "오류:", err)
		os.Exit(1)
	}
}
