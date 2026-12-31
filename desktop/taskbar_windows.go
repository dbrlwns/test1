package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// 제목 줄이 없는 창을 최대화하면 화면을 빈틈없이 덮는다. 그러면 자동으로 숨는 작업 표시줄이 마우스를 화면 끝에
// 대도 올라오지 않을 수 있다. 그래서 작업 표시줄이 숨어 있는 쪽을 한 픽셀 비운다. 크롬도 이렇게 한다.

var (
	user32          = windows.NewLazySystemDLL("user32.dll")
	sendMessage     = user32.NewProc("SendMessageW")
	isZoomed        = user32.NewProc("IsZoomed")
	shAppBarMessage = windows.NewLazySystemDLL("shell32.dll").NewProc("SHAppBarMessage")
)

const (
	wmNCCalcSize        = 0x0083 // 창의 안쪽 크기를 정하라는 신호
	abmGetAutoHideBarEx = 11     // 화면의 한쪽에 숨은 작업 표시줄이 있는지 묻는다
)

type appBarData struct {
	size     uint32
	window   uintptr
	callback uint32
	edge     uint32
	rect     windows.Rect
	param    uintptr
}

func init() { intercept = keepTaskbar }

var measuring bool // Wails에 크기를 정하게 시키는 중이다. 창의 신호는 한 고루틴만 받으므로 잠그지 않는다

// keepTaskbar는 최대화한 창의 크기를 Wails가 정하게 한 다음, 숨은 작업 표시줄이 있는 쪽을 한 픽셀 줄인다.
func keepTaskbar(window uintptr, message uint32, wParam, lParam uintptr) (result uintptr, handled bool) {
	if message != wmNCCalcSize || wParam == 0 || measuring {
		return 0, false
	}
	if zoomed, _, _ := isZoomed.Call(window); zoomed == 0 {
		return 0, false
	}
	measuring = true
	result, _, _ = sendMessage.Call(window, uintptr(message), wParam, lParam)
	measuring = false

	area := *(**windows.Rect)(unsafe.Pointer(&lParam)) // 창의 안쪽이 될 자리. 여기에 적으면 윈도우가 따른다
	screen := *area
	for edge, side := range []struct { // 윈도우가 정한 번호의 순서다
		line *int32
		move int32
	}{{&area.Left, 1}, {&area.Top, 1}, {&area.Right, -1}, {&area.Bottom, -1}} {
		bar := appBarData{size: uint32(unsafe.Sizeof(appBarData{})), edge: uint32(edge), rect: screen}
		if found, _, _ := shAppBarMessage.Call(abmGetAutoHideBarEx, uintptr(unsafe.Pointer(&bar))); found != 0 {
			*side.line += side.move
		}
	}
	return result, true
}
