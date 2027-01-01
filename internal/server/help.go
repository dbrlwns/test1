package server

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// shortcuts는 단축키 화면에 나오는 모든 키다. 키가 비어 있으면 제목이다.
var shortcuts = []struct{ key, does string }{
	{"", "Ctrl+B를 눌렀다 뗀 뒤"},
	{"T", "새 탭 만들기"},
	{"1 ~ 9", "그 번호의 탭으로 가기. " + alertDone + " 답변 끝남, " + alertWaiting + " 대답 기다림, " + alertWorking + " 답하는 중"},
	{"N", "지금 탭을 두 칸으로 나누기"},
	{"S", "두 칸을 좌우나 위아래로 바꾸기"},
	{"← →", "옆 칸으로 가기. ↑ ↓도 돼요"},
	{"Z", "지금 칸만 크게 보기. 한 번 더 누르면 되돌리기"},
	{"W", "지금 칸 닫기. 칸이 하나면 탭이 닫혀요"},
	{"R", "칸 크기 바꾸기: → 크게, ← 작게, = 똑같이, Enter 끝내기"},
	{"U", "지나간 화면 올려 보기와 복사"},
	{"/", "지난 명령과 Claude 대화 찾기, 지우기"},
	{"P", "시크릿 모드 켜고 끄기. 켠 동안에는 저장하지 않아요"},
	{"M", "마우스 켜고 끄기. 끄면 터미널 앱이 원래대로 써요"},
	{"D", "화면만 닫기. 셸은 계속 돌아요"},
	{"Ctrl+B", "셸에 Ctrl+B 보내기"},
	{"", "올려 보는 동안"},
	{"↑↓ U D", "한 줄씩, 한 쪽씩 넘기기. fn+↑ fn+↓도 돼요"},
	{"Space", "여기부터 여러 줄 고르기. Enter 복사, Esc 끝내기"},
	{"", "알아 두기"},
	{"드래그", "그 칸의 글자를 바로 복사. 두 번 누르면 낱말, 세 번은 줄"},
	{"휠", "올려 보기. Claude 칸에서는 fn+↑ ↓도 돼요"},
	{"⌘+ ⌘-", "글자 크기. ttyl이 아니라 터미널 앱의 단축키예요"},
}

// help는 Ctrl+B ? 로 여는 단축키 화면이다.
type help struct {
	top int // 창이 낮아서 다 보이지 않을 때, 맨 위에 보이는 줄
}

// key는 키 하나를 처리한다. 화살표가 아니면 화면을 닫아야 하므로 true를 돌려준다.
func (h *help) key(key string) (closed bool) {
	step := vertical(key)
	h.top = max(h.top+step, 0)
	return step == 0
}

func (h *help) draw(cols, rows int) (lines []string) {
	lines = append(lines, "\x1b[1m"+fit(" 단축키", cols)+ansi.ResetStyle)
	room := max(rows-2, 0)
	h.top = min(h.top, max(len(shortcuts)-room, 0))
	for _, s := range shortcuts[h.top:min(h.top+room, len(shortcuts))] {
		if s.key == "" {
			lines = append(lines, "\x1b[1m"+fit(" "+s.does, cols)+ansi.ResetStyle)
		} else {
			lines = append(lines, fit("   "+fit(s.key, 9)+s.does, cols))
		}
	}
	for len(lines) < rows-1 {
		lines = append(lines, strings.Repeat(" ", cols))
	}
	guide := " 아무 키나 누르면 닫혀요"
	if room < len(shortcuts) {
		guide = " ↑↓ 넘기기 · 다른 키를 누르면 닫혀요"
	}
	return append(lines, "\x1b[7m"+fit(guide, cols)+ansi.ResetStyle)
}
