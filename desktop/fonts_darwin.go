package main

/*
#cgo LDFLAGS: -framework CoreText -framework CoreFoundation
#include <CoreText/CoreText.h>
#include <stdlib.h>

static CFIndex familyCount(CFArrayRef names) { return names ? CFArrayGetCount(names) : 0; }

// 다 쓴 글자는 부른 쪽에서 free한다.
static char *familyName(CFArrayRef names, CFIndex i) {
	CFStringRef name = CFArrayGetValueAtIndex(names, i);
	CFIndex size = CFStringGetMaximumSizeForEncoding(CFStringGetLength(name), kCFStringEncodingUTF8) + 1;
	char *text = malloc(size);
	if (text && !CFStringGetCString(name, text, size, kCFStringEncodingUTF8)) text[0] = 0;
	return text;
}

static void releaseNames(CFArrayRef names) { if (names) CFRelease(names); }
*/
import "C"

import (
	"strings"
	"unsafe"
)

// fontFamilies는 설치된 글꼴의 이름이다. 터미널에 쓸 수 있는 것을 고르는 일은 화면(frontend/settings.js)이 한다.
func fontFamilies() []string {
	names := C.CTFontManagerCopyAvailableFontFamilyNames()
	defer C.releaseNames(names)
	families := []string{}
	for i := range C.familyCount(names) {
		text := C.familyName(names, i)
		if name := C.GoString(text); name != "" && !strings.HasPrefix(name, ".") { // 점으로 시작하면 맥이 속으로만 쓰는 글꼴이다
			families = append(families, name)
		}
		C.free(unsafe.Pointer(text))
	}
	return families
}
