package pane

import (
	"strings"
	"testing"
)

func TestRepeat(t *testing.T) {
	const output = "ab\x1b[2b ─\x1b[5b|가\x1b[b \x1b[31m█\x1b[3b\x1b[0m끝"
	const want = "abbb ──────|가가 \x1b[31m████\x1b[m끝"
	for i := range len(output) + 1 { // 신호가 어디에서 끊겨 와도 같아야 한다
		p := watched(40, 1)
		p.Update([]byte(output[:i]))
		p.Update([]byte(output[i:]))
		if got := strings.TrimRight(p.Screen.Render(), " "); got != want {
			t.Fatalf("%d번째에서 끊었을 때 화면이 %q, 기대한 값 %q", i, got, want)
		}
	}
}
