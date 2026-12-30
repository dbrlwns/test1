package client

import (
	"syscall"

	"golang.org/x/sys/windows"
)

// detached는 서버를 앱과 앱이 켜진 콘솔에서 떼어 낸다. 그래야 창을 닫아도 서버가 같이 꺼지지 않는다.
var detached = &syscall.SysProcAttr{CreationFlags: windows.DETACHED_PROCESS | windows.CREATE_NEW_PROCESS_GROUP}
