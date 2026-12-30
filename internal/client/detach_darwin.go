package client

import "syscall"

// detached는 서버를 이 터미널 창에서 떼어 낸다. 그래야 창을 닫아도 서버가 같이 꺼지지 않는다.
var detached = &syscall.SysProcAttr{Setsid: true}
