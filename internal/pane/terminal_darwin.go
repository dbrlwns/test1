package pane

/*
#include <libproc.h>
*/
import "C"

import (
	"os"
	"os/exec"
	"syscall"
	"time"
	"unsafe"

	"github.com/creack/pty"

	"ttyl/internal/message"
)

// terminal은 셸과, 셸이 연결된 가짜 터미널(PTY)이다. 윈도우에서 같은 일을 하는 것은 terminal_windows.go에 있다.
type terminal struct {
	*os.File
	shell *exec.Cmd
}

// shellCommand는 칸에서 띄울 셸이다.
func shellCommand() *exec.Cmd {
	path := os.Getenv("SHELL")
	if path == "" {
		path = "/bin/sh"
	}
	shell := exec.Command(path)
	if os.Getenv(message.LoginKey) != "" {
		shell.Args = append(shell.Args, "-l")
	}
	return shell
}

func startTerminal(shell *exec.Cmd, width, height int) (*terminal, error) {
	file, err := pty.StartWithSize(shell, winsize(width, height))
	if err != nil {
		return nil, err
	}
	return &terminal{File: file, shell: shell}, nil
}

func (t *terminal) resize(width, height int) { pty.Setsize(t.File, winsize(width, height)) }

// folder는 셸이 지금 있는 폴더다. 셸에게 물으면 명령을 실행하는 동안 답을 받을 수 없어서, 맥에 물어본다.
func (t *terminal) folder() string {
	var info C.struct_proc_vnodepathinfo
	size := C.int(unsafe.Sizeof(info))
	if C.proc_pidinfo(C.int(t.shell.Process.Pid), C.PROC_PIDVNODEPATHINFO, 0, unsafe.Pointer(&info), size) != size {
		return ""
	}
	return C.GoString(&info.pvi_cdir.vip_path[0])
}

// hangup은 셸에 터미널이 닫혔다고 알린다.
// bash는 막 켜지는 동안 이 신호를 놓칠 때가 있어서, 1초가 지나도 끝나지 않으면 강제로 끝낸다.
func (t *terminal) hangup() {
	t.shell.Process.Signal(syscall.SIGHUP)
	time.AfterFunc(time.Second, func() { t.shell.Process.Kill() })
}

// wait은 셸이 끝날 때까지 기다린다.
func (t *terminal) wait() { t.shell.Wait() }

func winsize(width, height int) *pty.Winsize {
	return &pty.Winsize{Cols: uint16(width), Rows: uint16(height)}
}
