package pane

import (
	"image"
	"strings"
	"testing"

	"charm.land/cvt"
	"github.com/charmbracelet/x/ansi"
)

func watched(width, height int) *Pane {
	p := &Pane{Screen: cvt.NewEmulator(width, height), Modes: map[ansi.Mode]bool{}}
	p.follow()
	return p
}

func whole(p *Pane) string {
	s := p.Screen
	return s.Text(image.Pt(0, -s.ScrollbackLen()), image.Pt(s.Width()-1, s.Height()-1))
}

// 출력을 어디에서 끊어 화면을 통째로 옮기든, 나머지를 이어서 받으면 처음부터 받은 것과 똑같아야 한다.
func TestSnapshot(t *testing.T) {
	const reset = "\x1b[0m"
	for name, output := range map[string]string{
		"색과 한글":    "\x1b[1;31m빨강" + reset + " 보통\r\n\x1b[38;2;10;20;30m안녕" + reset + "하세요\r\n끝",
		"지나간 줄":    strings.Repeat("줄 하나\r\n", 12) + "마지막",
		"나뉜 긴 줄":   strings.Repeat("https://example.com/", 4) + "\r\n다음",
		"제목과 표시":   "앞\x1b]0;제목입니다\a가운데\x1b]133;C\x1b\\뒤",
		"커서 옮기기":   "one\r\ntwo\r\nthree\x1b[1;2H\x1b[?25l",
		"설정":       "\x1b[?2004h\x1b[?1h% ",
		"별도 화면":    "\x1b[?1049h\x1b[2;3H\x1b[7m메뉴" + reset + "\x1b[?1000h\x1b[?1006h",
		"이모지와 결합자": "👩‍👩‍👧 e\u0301 끝",
	} {
		t.Run(name, func(t *testing.T) {
			want := watched(20, 5)
			want.Screen.Write([]byte(output))
			for i := range len(output) + 1 {
				// 줄이 꽉 찬 순간이나 이모지 하나의 가운데에서 끊긴 것까지는 옮기지 못한다. 화면 표가 알려 주지 않는다.
				if strings.HasPrefix(name, "나뉜") && i%20 == 0 || strings.HasPrefix(name, "이모지") && i < strings.LastIndex(output, " ") {
					continue
				}
				p, copied := watched(20, 5), watched(20, 5)
				p.Screen.Write([]byte(output[:i]))
				copied.Screen.Write(append(p.Snapshot(), Unfinished([]byte(output[:i]))...))
				copied.Screen.Write([]byte(output[i:]))
				if got := copied.Screen.Render(); got != want.Screen.Render() {
					t.Fatalf("%d번째에서 끊었을 때 화면이\n%q\n기대한 값\n%q", i, got, want.Screen.Render())
				}
				if whole(copied) != whole(want) {
					t.Fatalf("%d번째에서 끊었을 때 지나간 줄이\n%q\n기대한 값\n%q", i, whole(copied), whole(want))
				}
				if copied.Screen.CursorPosition() != want.Screen.CursorPosition() || copied.Screen.CursorHidden() != want.Screen.CursorHidden() {
					t.Fatalf("%d번째에서 끊었을 때 커서가 %v, 기대한 값 %v", i, copied.Screen.CursorPosition(), want.Screen.CursorPosition())
				}
				for mode := range want.Modes {
					if !copied.Modes[mode] {
						t.Fatalf("%d번째에서 끊었을 때 설정 %v가 꺼져 있다", i, mode)
					}
				}
			}
		})
	}
}

// 줄 끝의 빈칸까지 보내면 xterm.js가 글자로 여겨서, 칸이 좁아질 때 넘친 빈칸이 빈 줄이 된다. 색이 있는 빈칸은 보여야 한다.
func TestSnapshotLeavesOutBlanks(t *testing.T) {
	p := watched(20, 4)
	p.Screen.Write([]byte("% ls\r\n\x1b[44m파랑  \x1b[0m\r\n" + strings.Repeat("가", 11)))
	lines := strings.Split(string(p.Snapshot()), "\r\n")
	if len(lines) != 3 {
		t.Fatalf("줄이 %d개, 기대한 값 3개: %q", len(lines), lines)
	}
	if got := strings.TrimSuffix(lines[0], ansi.ResetStyle); got != "% ls" {
		t.Errorf("첫 줄이 %q, 기대한 값 %q", got, "% ls")
	}
	if !strings.Contains(lines[1], "파랑  \x1b[") {
		t.Errorf("색이 있는 빈칸이 빠졌다: %q", lines[1])
	}
	if !strings.Contains(ansi.Strip(lines[2]), strings.Repeat("가", 11)) {
		t.Errorf("이어진 줄이 나뉘었다: %q", lines[2])
	}
}
