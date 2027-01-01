package server

import (
	"regexp"
	"slices"
	"strconv"
	"time"

	"ttyl/internal/pane"
)

const (
	wheelLines  = 3                      // 휠 신호 하나에 굴리는 줄 수
	clickWindow = 400 * time.Millisecond // 이 안에 같은 자리를 다시 누르면 이어서 누른 것으로 본다
	dividerRest = 100 * time.Millisecond // 구분선을 끄는 동안 크기를 바꾸는 간격. 셸이 프롬프트를 다시 그릴 틈이다.
)

// 마우스 신호의 단추 값. 터미널이 이 값들을 더해서 보낸다.
const (
	shiftAltCtrl = 4 | 8 | 16
	motion       = 32
	wheel        = 64
)

var (
	mouseSignal = regexp.MustCompile(`\x1b\[<(\d+);(\d+);(\d+)([Mm])`)
	mouseHead   = regexp.MustCompile(`\x1b\[<[\d;]*$`)
)

// mouse는 마우스 신호 하나다. 자리는 창의 왼쪽 위에서 센다.
type mouse struct {
	button, x, y int
	release      bool
}

func (m mouse) left() bool { return m.button&^(shiftAltCtrl|motion) == 0 }

// pointer는 접속한 창 하나의 마우스다.
type pointer struct {
	unread []byte    // 아직 끝까지 오지 않은 신호
	grab   grab      // 누르고 있는 것
	moved  time.Time // 구분선을 마지막으로 옮긴 때

	pushed time.Time // 마지막으로 누른 때와 자리, 이어서 누른 횟수
	at     mouse
	count  int
}

// grab은 마우스를 누른 채로 끌고 있는 것이다.
type grab struct {
	kind grabKind
	pane *pane.Pane
	x, y int // 누른 자리. 칸의 왼쪽 위에서 센다.
	unit pane.Unit
}

type grabKind int

const (
	grabNothing grabKind = iota
	grabText             // 글자를 고른다
	grabDivider          // 구분선을 옮긴다
	grabProgram          // 칸 안의 프로그램이 마우스를 쓴다
)

// cut은 data에서 첫 마우스 신호를 찾아, 그 앞의 키 입력과 나눈다. 신호가 없으면 m이 nil이고 모두 키 입력이다.
func (p *pointer) cut(data []byte) (keys []byte, m *mouse, rest []byte) {
	data = append(p.unread, data...)
	p.unread = nil
	at := mouseSignal.FindSubmatchIndex(data)
	if at == nil {
		if head := mouseHead.FindIndex(data); head != nil { // 빨리 끌면 신호가 둘로 나뉘어 올 수 있다
			p.unread = slices.Clone(data[head[0]:])
			data = data[:head[0]]
		}
		return data, nil, nil
	}
	number := func(i int) int {
		n, _ := strconv.Atoi(string(data[at[2*i]:at[2*i+1]]))
		return n
	}
	m = &mouse{button: number(1), x: number(2) - 1, y: number(3) - 1, release: data[at[8]] == 'm'}
	return data[:at[0]], m, data[at[1]:]
}

// point는 마우스 신호 하나를 처리한다. 셸에 쓰거나 복사하는 일은 멈출 수 있어서, 잠금을 푼 뒤에 한다.
func (k *keyboard) point(m mouse) {
	a := k.app
	a.mu.Lock()
	later := k.handle(m)
	a.mu.Unlock()
	a.requestDraw()
	if later != nil {
		later()
	}
	k.typed(nil) // 누르면서 지운 안내가 아직 필요하면 다시 보여 준다
}

func (k *keyboard) handle(m mouse) (later func()) {
	a, p := k.app, &k.pointer
	if !a.mouse || a.active == nil || a.search != nil || a.help != nil {
		p.grab = grab{}
		return nil
	}
	switch {
	case m.button&wheel != 0:
		return k.roll(m)
	case m.release:
		g := p.grab
		p.grab = grab{}
		return k.drag(g, m)
	case m.button&motion != 0:
		return k.drag(p.grab, m)
	}
	p.grab = grab{}
	k.asked, a.notice = nil, ""
	return k.push(m)
}

// under는 (x, y)에 있는 칸이 몇 번째인지 찾는다. 칸 아래의 안내 줄도 그 칸으로 본다. 없으면 -1이다.
func (t *tab) under(x, y int) int {
	return slices.IndexFunc(t.panes, func(p *pane.Pane) bool {
		return t.shows(p) && p.X <= x && x < p.X+p.Screen.Width() && p.Y <= y && y <= p.Y+p.Screen.Height()
	})
}

// onDivider는 (x, y)가 두 칸 사이의 구분선인지 알려 준다.
func (t *tab) onDivider(x, y int) bool {
	if len(t.panes) < 2 || t.zoomed {
		return false
	}
	second := t.panes[1]
	if t.stacked {
		return y == second.Y-1
	}
	return x == second.X-1 && y >= second.Y
}

// push는 단추를 눌렀을 때의 일이다. 탭이나 칸으로 옮겨 가고, 끌 수 있는 것이면 잡아 둔다.
func (k *keyboard) push(m mouse) (later func()) {
	a, t := k.app, k.app.active
	if m.y < a.top() {
		if i := slices.IndexFunc(a.tabEnds, func(end int) bool { return m.x < end }); m.left() && i >= 0 && i < len(a.tabs) && a.tabs[i] != t {
			a.activate(a.tabs[i])
		}
		return nil
	}
	if m.left() && t.onDivider(m.x, m.y) {
		k.pointer.grab = grab{kind: grabDivider}
		return nil
	}
	i := t.under(m.x, m.y)
	if i < 0 {
		return nil
	}
	visiting := t.focus != i
	t.focus = i
	p := t.panes[i]
	x, y := m.x-p.X, m.y-p.Y
	if y == p.Screen.Height() {
		return nil
	}
	if p.Scroll == nil && p.WantsMouse() {
		k.pointer.grab = grab{kind: grabProgram, pane: p}
		if !visiting { // 보러 오기만 한 것은 답이 아니다
			answer(p, "\r") // Claude의 선택지는 눌러서도 고를 수 있다
		}
		return write(p, p.MouseKeys(m.button, x, y, false))
	}
	if !m.left() {
		return nil
	}
	g := grab{kind: grabText, pane: p, x: x, y: y, unit: pane.Unit(k.pointer.clicks(m))}
	k.pointer.grab = g
	if g.unit > pane.Letters { // 끌지 않아도 낱말이나 줄이 골라진다
		g.start()
	}
	return nil
}

// clicks는 같은 자리를 이어서 몇 번 눌렀는지 센다. 네 번째는 다시 한 번이다.
func (p *pointer) clicks(m mouse) int {
	if time.Since(p.pushed) > clickWindow || m.x != p.at.x || m.y != p.at.y {
		p.count = 0
	}
	p.pushed, p.at, p.count = time.Now(), m, p.count%3+1
	return p.count
}

// start는 글자를 고르기 시작한다. 고르는 동안 글자가 움직이지 않도록, 화면을 베껴 둔 올려 보기를 쓴다.
func (g grab) start() {
	if g.pane.Scroll == nil {
		g.pane.StartScroll()
	}
	g.pane.Scroll.Drag(g.x, g.y, g.unit)
}

// drag는 단추를 누른 채로 움직이거나 뗐을 때의 일이다.
func (k *keyboard) drag(g grab, m mouse) (later func()) {
	a := k.app
	if g.kind == grabDivider {
		if m.release || time.Since(k.pointer.moved) >= dividerRest {
			a.moveDivider(m)
			k.pointer.moved = time.Now()
		}
		return nil
	}
	p := g.pane
	if p == nil || !slices.Contains(a.active.panes, p) {
		return nil // 잡은 것이 없거나, 그사이 칸이 닫혔다
	}
	x, y := m.x-p.X, m.y-p.Y
	if g.kind == grabProgram {
		return write(p, p.MouseKeys(m.button, x, y, m.release))
	}
	dragging := p.Scroll != nil && p.Scroll.Dragging()
	if !dragging {
		if m.release || x == g.x && y == g.y {
			return nil // 누르기만 했다
		}
		g.start()
	}
	s := p.Scroll
	s.DragTo(x, y)
	if !m.release {
		return nil
	}
	text := s.Text()
	s.Drop()
	if !s.ByLine && s.AtBottom() {
		p.Scroll = nil
	}
	if text == "" { // 빈 곳을 끌었다고 클립보드를 비우면 안 된다
		return nil
	}
	return func() { a.copy(text) }
}

// roll은 휠을 굴렸을 때의 일이다. 선택된 칸이 아니라 마우스가 놓인 칸이 움직인다.
func (k *keyboard) roll(m mouse) (later func()) {
	step := 0
	switch m.button &^ (shiftAltCtrl | motion) {
	case wheel:
		step = -1
	case wheel + 1:
		step = +1
	}
	t := k.app.active
	i := t.under(m.x, m.y)
	if i < 0 || step == 0 {
		return nil
	}
	p := t.panes[i]
	x, y := m.x-p.X, m.y-p.Y
	if p.Scroll == nil {
		if p.WantsMouse() {
			return write(p, p.MouseKeys(m.button, x, y, false))
		}
		if keys := p.WheelKeys(step * wheelLines); keys != nil {
			return write(p, keys)
		}
		if step > 0 || p.Screen.ScrollbackLen() == 0 {
			return nil
		}
		p.StartScroll()
	}
	s := p.Scroll
	s.Roll(step * wheelLines)
	switch {
	case s.Dragging():
		s.DragTo(x, min(max(y, 0), p.Screen.Height()-1))
	case step > 0 && s.AtBottom() && !s.ByLine:
		p.Scroll = nil
	}
	return nil
}

// moveDivider는 구분선을 마우스가 있는 곳으로 옮긴다.
func (a *app) moveDivider(m mouse) {
	if len(a.active.panes) < 2 || a.active.zoomed {
		return
	}
	first := m.x
	if a.active.stacked {
		first = m.y - a.top()
	}
	length, least := a.divided()
	first = max(min(first, length-1-least), least)
	if now, _ := split(length, a.active.ratio); first != now && length >= 2*least+1 {
		a.divide(first)
	}
}

func write(p *pane.Pane, keys []byte) (later func()) {
	if len(keys) == 0 {
		return nil
	}
	return func() { p.Write(keys) }
}

func (a *app) toggleMouse() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.mouse = !a.mouse
	a.notice = "마우스를 다시 켰어요. 드래그하면 바로 복사돼요."
	if !a.mouse {
		a.notice = "마우스를 껐어요. 이제 터미널 앱이 원래대로 써요. 다시 켜려면 Ctrl+B 떼고 M"
	}
	a.requestDraw()
}
