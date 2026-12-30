package server

import (
	"os"

	"golang.org/x/sys/windows"
)

// lock은 파일을 잠근다. 다른 서버가 이미 잠갔으면 taken이 참이다. 서버가 갑자기 죽어도 저절로 풀린다.
func lock(file *os.File) (taken bool, err error) {
	err = windows.LockFileEx(windows.Handle(file.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY,
		0, 1, 0, new(windows.Overlapped))
	if err == windows.ERROR_LOCK_VIOLATION {
		return true, nil
	}
	return false, err
}
