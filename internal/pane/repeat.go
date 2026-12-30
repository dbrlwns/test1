package pane

import (
	"bytes"
	"regexp"
	"slices"
	"strconv"
	"unicode/utf8"
)

// 앞 글자를 n번 더 쓰라는 신호(REP)다. Claude가 가로줄을 그릴 때 쓴다.
var repeatSignal = regexp.MustCompile(`\x1b\[([0-9]*)b`)

// spellOut은 반복하라는 신호를 글자로 풀어 쓴다. cvt 1.1.0은 영어가 아닌 글자를 기억하지 못해서, "─"를 반복해야 할 때
// 그 앞에 나온 영어 글자를 반복한다. 앞 글자가 영어면 cvt가 제대로 하므로 그대로 둔다.
func (p *Pane) spellOut(output []byte) []byte {
	output = append(p.held, output...)
	p.held = nil
	// 신호가 도중에 끊겼으면 나머지가 올 때까지 갖고 있는다. 반복 신호보다 긴 것은 볼 필요가 없다.
	if rest := Unfinished(output); len(rest) <= len("\x1b[65535") {
		p.held = slices.Clone(rest)
		output = output[:len(output)-len(rest)]
	}
	if len(output) == 0 {
		return nil
	}

	var spelled []byte
	from, before := 0, p.last
	for _, at := range repeatSignal.FindAllSubmatchIndex(output, -1) {
		if at[0] > 0 {
			before = lastLetter(output[:at[0]])
		}
		if before == nil {
			continue
		}
		n, _ := strconv.Atoi(string(output[at[2]:at[3]]))
		n = min(max(n, 1), p.Screen.Width()*p.Screen.Height()) // 화면을 가득 채우고 나면 더 써도 같다
		spelled = append(append(spelled, output[from:at[0]]...), bytes.Repeat(before, n)...)
		from = at[1]
	}
	p.last = slices.Clone(lastLetter(output))
	return append(spelled, output[from:]...)
}

// lastLetter는 맨 끝의 글자를 돌려준다. 영어나 신호로 끝나면 nil이다.
func lastLetter(output []byte) []byte {
	r, size := utf8.DecodeLastRune(output)
	if r < utf8.RuneSelf || r == utf8.RuneError {
		return nil
	}
	return output[len(output)-size:]
}
