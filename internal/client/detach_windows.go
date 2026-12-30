package client

import (
	"syscall"

	"golang.org/x/sys/windows"
)

// detached는 서버를 앱과 앱이 켜진 콘솔에서 떼어 낸다. 그래야 창을 닫아도 서버가 같이 꺼지지 않는다.
// CREATE_NEW_PROCESS_GROUP은 함께 쓰지 않는다. Ctrl+C를 무시하는 설정이 켜지고, 그것을 셸과 셸이 켠 프로그램까지 물려받는다.
var detached = &syscall.SysProcAttr{CreationFlags: windows.DETACHED_PROCESS}
