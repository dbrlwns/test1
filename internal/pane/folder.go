package pane

/*
#include <libproc.h>
*/
import "C"

import "unsafe"

// Folder는 셸이 지금 있는 폴더다. 셸이 끝났으면 빈 글자를 돌려준다.
// 셸에게 물으면 명령을 실행하는 동안 답을 받을 수 없어서, 맥에 물어본다.
func (p *Pane) Folder() string {
	var info C.struct_proc_vnodepathinfo
	size := C.int(unsafe.Sizeof(info))
	if C.proc_pidinfo(C.int(p.shell.Process.Pid), C.PROC_PIDVNODEPATHINFO, 0, unsafe.Pointer(&info), size) != size {
		return ""
	}
	return C.GoString(&info.pvi_cdir.vip_path[0])
}
