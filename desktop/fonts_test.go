package main

import (
	"runtime"
	"slices"
	"testing"
)

// 글꼴 목록은 운영체제에 직접 물어본다. 늘 들어 있는 글꼴이 나오는지 본다.
func TestFontFamilies(t *testing.T) {
	want := map[string]string{"darwin": "Menlo", "windows": "Consolas"}[runtime.GOOS]
	for range 2 { // 설정 창을 열 때마다 부른다
		if families := fontFamilies(); !slices.Contains(families, want) {
			t.Errorf("글꼴 %d개 가운데 %s가 없다", len(families), want)
		}
	}
}
