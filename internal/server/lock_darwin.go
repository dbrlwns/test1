package server

import (
	"os"
	"syscall"
)

// lock은 파일을 잠근다. 다른 서버가 이미 잠갔으면 taken이 참이다. 서버가 갑자기 죽어도 저절로 풀린다.
func lock(file *os.File) (taken bool, err error) {
	err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if err == syscall.EWOULDBLOCK {
		return true, nil
	}
	return false, err
}
