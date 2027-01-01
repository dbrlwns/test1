package main

import (
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	getDC            = user32.NewProc("GetDC")
	releaseDC        = user32.NewProc("ReleaseDC")
	enumFontFamilies = windows.NewLazySystemDLL("gdi32.dll").NewProc("EnumFontFamiliesExW")
)

// logFont는 윈도우의 LOGFONTW다.
type logFont struct {
	_       [5]int32
	_       [3]byte
	charSet byte
	_       [4]byte
	face    [32]uint16
}

// fontFamilies는 설치된 글꼴의 이름이다. 터미널에 쓸 수 있는 것을 고르는 일은 화면(frontend/settings.js)이 한다.
func fontFamilies() []string {
	fontsMu.Lock()
	defer fontsMu.Unlock()
	foundFonts = map[string]bool{}
	screen, _, _ := getDC.Call(0)
	defer releaseDC.Call(0, screen)
	every := logFont{charSet: 1} // DEFAULT_CHARSET. 이름을 비우면 모든 글꼴을 알려 준다
	enumFontFamilies.Call(screen, uintptr(unsafe.Pointer(&every)), foundFont, 0, 0)
	families := []string{}
	for name := range foundFonts {
		families = append(families, name)
	}
	return families
}

var (
	fontsMu    sync.Mutex
	foundFonts map[string]bool // 같은 글꼴을 문자 집합마다 한 번씩 알려 줘서 모아 둔다
	// 윈도우에 넘긴 함수는 다시 거둘 수 없어서 하나만 만들어 둔다.
	foundFont = syscall.NewCallback(func(font *logFont, _, _, _ uintptr) uintptr {
		if name := windows.UTF16ToString(font.face[:]); name != "" && !strings.HasPrefix(name, "@") { // @는 세로쓰기용이다
			foundFonts[name] = true
		}
		return 1 // 계속 찾는다
	})
)
