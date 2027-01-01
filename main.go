//go:build !windows

// 창을 닫아도 작업이 계속되는 다중 터미널. 프로그램은 하나지만 두 가지 역할로 나뉘어 돌아간다.
//
//	internal/client   화면 담당: 키 입력을 서버에 보내고, 서버가 보낸 그림을 보여 준다
//	internal/server   서버: 뒤에서 계속 돌면서 칸들을 한 화면으로 합친다
//	internal/message  둘이 주고받는 내용
//	internal/claude   칸에서 켠 Claude와 나눈 대화를 서버에 알린다
//
// 서버는 아래 둘을 가져다 쓴다.
//
//	internal/pane     칸 하나: 셸 + 가짜 터미널 + 화면 표
//	internal/history  명령 기록을 SQLite에 저장하고 찾는다
package main

import (
	"fmt"
	"os"

	"ttyl/internal/claude"
	"ttyl/internal/client"
	"ttyl/internal/server"
)

func main() {
	var err error
	switch {
	case len(os.Args) == 4 && os.Args[1] == "server": // 화면 담당이 서버를 띄울 때만 쓴다.
		err = server.Run(os.Args[2], os.Args[3])
	case len(os.Args) == 3 && os.Args[1] == "hook": // Claude Code가 부를 때만 쓴다.
		claude.Hook(os.Args[2], os.Stdin)
	default:
		err = client.Run()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "오류:", err)
		os.Exit(1)
	}
}
