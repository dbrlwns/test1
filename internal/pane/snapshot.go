package pane

import (
	"bytes"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

// Snapshot은 지금까지의 화면을 다른 터미널에 똑같이 그리는 신호다. 비어 있는 터미널에 써야 한다.
// 데스크톱 앱이 접속했을 때, 또는 출력이 너무 많아 다 보내지 못했을 때 쓴다.
func (p *Pane) Snapshot() []byte {
	screen := p.Screen
	var out bytes.Buffer
	if screen.IsAltScreen() {
		out.WriteString(ansi.SetModeAltScreenSaveCursor)
	}
	rows := p.rows()
	for i, r := range rows {
		if r.joined { // 이어진 줄은 터미널이 스스로 넘기게 둬야, 너비를 바꿀 때 한 줄로 다시 이어진다
			out.WriteString(r.styled + ansi.ResetStyle)
			continue
		}
		// 줄 끝의 빈칸은 뺀다. xterm.js는 받은 빈칸도 글자로 여겨서, 칸이 좁아지면 넘친 빈칸을 다음 줄로 보낸다.
		out.WriteString(strings.TrimRight(r.styled, " ") + ansi.ResetStyle)
		if i < len(rows)-1 {
			out.WriteString("\r\n")
		}
	}
	for mode := range p.Modes {
		switch mode {
		case ansi.ModeAltScreen, ansi.ModeAltScreenSaveCursor, ansi.ModeSynchronizedOutput:
		default:
			out.WriteString(ansi.SetMode(mode))
		}
	}
	cursor := screen.CursorPosition()
	fmt.Fprintf(&out, "\x1b[%d;%dH", cursor.Y+1, cursor.X+1)
	out.WriteString(p.pen.String())
	if screen.CursorHidden() {
		out.WriteString(ansi.HideCursor)
	}
	return out.Bytes()
}

// Unfinished는 출력의 끝에서, 도중에 끊긴 신호나 글자를 찾는다. 셸의 출력은 아무 데서나 나뉘어 온다.
// 여기서 Snapshot을 보내면 앞부분이 사라지므로, 이것을 뒤에 붙여야 나머지가 이어진다.
func Unfinished(output []byte) []byte {
	if at := bytes.LastIndexByte(output, '\x1b'); at >= 0 && !finished(output[at:]) {
		return output[at:]
	}
	for i := 1; i <= min(utf8.UTFMax-1, len(output)); i++ {
		if last := output[len(output)-i:]; utf8.RuneStart(last[0]) {
			if !utf8.FullRune(last) {
				return last
			}
			break
		}
	}
	return nil
}

// finished는 Esc로 시작하는 신호가 끝까지 왔는지 알려 준다. 뒤에 다른 글자가 더 있어도 된다.
func finished(signal []byte) bool {
	if len(signal) < 2 {
		return false
	}
	between := func(from, to byte) bool {
		return bytes.ContainsFunc(signal[2:], func(r rune) bool { return rune(from) <= r && r <= rune(to) })
	}
	switch signal[1] {
	case '[':
		return between('@', '~')
	case ']':
		return bytes.IndexByte(signal, '\a') >= 0 // Esc \로 끝났으면 그 Esc가 마지막이라 여기로 오지 않는다
	case 'P', 'X', '^', '_':
		return false
	}
	return signal[1] >= '0' || between('0', '~')
}
