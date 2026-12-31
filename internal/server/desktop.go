package server

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"exgo/internal/history"
	"exgo/internal/message"
	"exgo/internal/pane"
)

// 데스크톱 앱은 칸마다 터미널 화면(xterm.js)을 따로 갖고 있다. 그래서 여기서는 칸들을 한 화면으로 합치지 않고,
// 셸의 출력을 칸마다 그대로 보낸다. 서버의 화면 표도 계속 맞춰 둔다. 기록하고, 다시 접속한 창에 보여 줄 때 쓴다.

const (
	// feedLimit보다 많이 밀리면 하나씩 보내지 않고, 지금 화면을 통째로 보낸다.
	feedLimit = 1 << 20
	// 끊긴 신호가 이보다 길면 이어 붙이기를 포기한다. 그림처럼 아주 긴 신호다.
	unfinishedLimit = 64 << 10
)

// feed는 칸 하나에서 앱에 보낼 출력이다.
type feed struct {
	sized      bool   // 앱이 칸의 크기를 알려 줬다. 그 전에 보내면 줄이 다르게 나뉜다
	fresh      bool   // 화면을 통째로 보내야 한다
	alt        bool   // 별도 화면(Claude, vim)일 때 통째로 보냈다. 앱은 그 뒤에 가려진 원래 화면을 모른다
	pending    []byte // 아직 보내지 않은 출력
	unfinished []byte // 출력의 끝에서 도중에 끊긴 신호
}

// startFeeds는 새로 접속한 창에 모든 칸을 처음부터 보내게 한다. 잠근 채로 부른다.
func (a *app) startFeeds() {
	a.feeds, a.ready, a.sentState, a.news = nil, true, "", nil
	if !a.desktop {
		return
	}
	a.search, a.help = nil, nil
	a.feeds = map[string]*feed{}
	for _, t := range a.tabs {
		for _, p := range t.panes {
			p.Scroll = nil // 앱에서는 xterm.js가 올려 보기를 맡는다
		}
	}
}

func (a *app) feedOf(p *pane.Pane) *feed {
	f := a.feeds[p.Key]
	if f == nil {
		f = &feed{fresh: true}
		a.feeds[p.Key] = f
	}
	return f
}

// feed는 셸의 출력을 앱에 보낼 것으로 적어 둔다. 화면 표에 적은 다음, 잠근 채로 부른다.
func (a *app) feed(p *pane.Pane, output []byte) {
	if !a.desktop {
		return
	}
	f := a.feedOf(p)
	f.unfinished = slices.Clone(pane.Unfinished(append(f.unfinished, output...)))
	if len(f.unfinished) > unfinishedLimit {
		f.unfinished = nil
	}
	if f.alt && !p.Screen.IsAltScreen() {
		f.fresh = true
	}
	if !f.fresh && len(f.pending)+len(output) > feedLimit {
		f.fresh = true
	}
	if f.fresh {
		f.pending = nil
		return
	}
	f.pending = append(f.pending, output...)
}

// update는 지난번에 보낸 뒤로 바뀐 것을 모은다. 없으면 nil이다. quiet은 한동안 바뀐 것이 없었다는 뜻이다.
func (a *app) update(quiet bool) *message.Update {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.active == nil {
		return nil
	}
	u := &message.Update{News: a.news}
	a.news = nil
	state := a.state()
	if text, err := json.Marshal(state); err == nil && string(text) != a.sentState {
		u.State, a.sentState = state, string(text)
	}
	if a.ready {
		u.Output = a.outputs(quiet)
		a.ready = len(u.Output) == 0
	}
	if u.State == nil && len(u.Output) == 0 && len(u.News) == 0 {
		return nil
	}
	return u
}

func (a *app) outputs(quiet bool) (outputs []message.Output) {
	for _, t := range a.tabs {
		for _, p := range t.panes {
			f := a.feedOf(p)
			switch {
			case !f.sized:
			case !f.fresh && len(f.pending) > 0:
				outputs = append(outputs, message.Output{Pane: p.Key, Data: f.pending})
				f.pending = nil
			case f.fresh && p.Modes[ansi.ModeSynchronizedOutput] && !quiet:
				// 프로그램이 화면을 그리는 도중이라 화면 표가 옛 모습을 보여 준다. 다 그릴 때까지 기다린다.
			case f.fresh:
				data := append(p.Snapshot(), f.unfinished...)
				outputs = append(outputs, message.Output{Pane: p.Key, Fresh: true, Data: data})
				f.fresh, f.alt = false, p.Screen.IsAltScreen()
			}
		}
	}
	return outputs
}

func (a *app) state() *message.State {
	s := &message.State{Active: slices.Index(a.tabs, a.active), Notice: desktopKeys.Replace(a.notice), Problem: a.problem}
	if a.unavailable != nil {
		s.Problem = a.unavailable.Error()
	}
	for _, t := range a.tabs {
		alert, status := t.alert()
		tab := message.Tab{Name: t.name(), Title: t.title, Color: t.color, Alert: alert, Status: status, Focus: t.focus, Stacked: t.stacked, Ratio: t.ratio, Zoomed: t.zoomed}
		for _, p := range t.panes {
			tab.Panes = append(tab.Panes, message.PaneState{Key: p.Key, Alert: p.Alert, Status: p.Status, Private: p.Private(), Records: p.Records(), Claude: strings.TrimSuffix(program(p), ".exe") == "claude"})
		}
		s.Tabs = append(s.Tabs, tab)
	}
	return s
}

// desktopKeys는 터미널 판의 단축키가 적힌 말을 앱의 단축키로 바꾼다. 앱의 단축키는 desktop/main.go의 메뉴에 있다.
var desktopKeys = strings.NewReplacer(
	"Ctrl+B 떼고 T", "⌘T",
	"Ctrl+B 떼고 N", "⌘D",
	"Ctrl+B 떼고 Z", "⇧⌘⏎",
	"Ctrl+B 떼고 /", "⌘F",
	"Ctrl+B W", "⌘W",
	"Ctrl+B 떼고 ", "⌘", // 탭 번호
)

// desk는 접속한 데스크톱 앱 하나다.
type desk struct {
	app    *app
	asked  *pane.Pane // 명령이 실행 중인데도 닫을지 물어본 칸
	search *search    // 마지막으로 찾은 기록. 그리는 일은 앱이 하므로 찾고 지우는 데만 쓴다
	number int        // 몇 번째로 찾은 것인지

	visited string // 방금 고른 칸. 고르느라 누른 마우스가 뒤따라 들어온다
}

// do는 앱이 시킨 일을 한다. 바로 답할 것이 있으면 돌려준다. 탭과 칸이 바뀐 것은 serve가 따로 알린다.
func (d *desk) do(m message.Action) *message.Update {
	a := d.app
	switch m.Do {
	case "join": // listen이 이미 맞이했다
		return nil
	case "ready":
		a.mu.Lock()
		a.ready = true
		a.mu.Unlock()
		a.requestDraw()
		return nil
	case "size":
		a.sizePane(m.Pane, m.Cols, m.Rows)
		return nil
	case "find", "read", "delete", "deleteSession", "again":
		return d.look(m)
	}

	if m.Do == "input" && (m.Text == "\x1b[I" || m.Text == "\x1b[O") {
		// 창이나 칸이 선택됐다가 풀렸다는 신호다. 키를 누른 것이 아니므로 알림이나 닫을지 물어본 것을 지우지 않는다.
		// 윈도우의 가짜 터미널은 늘 이 신호를 받겠다고 한다.
		a.mu.Lock()
		_, p := a.find(m.Pane)
		a.mu.Unlock()
		if p != nil {
			p.Write([]byte(m.Text))
		}
		return nil
	}

	asked := d.asked
	d.asked = nil
	a.setNotice("")
	switch m.Do {
	case "input":
		a.mu.Lock()
		_, p := a.find(m.Pane)
		keys := m.Text
		if strings.HasPrefix(keys, "\x1b[<0;") && strings.HasSuffix(keys, "M") { // 마우스 왼쪽 단추를 눌렀다
			if d.visited != m.Pane {
				keys = "\r" // 보러 온 것이 아니라 Claude의 선택지를 고른 것이다
			}
			d.visited = ""
		}
		if p != nil && answer(p, keys) {
			a.requestDraw()
		}
		a.mu.Unlock()
		if p != nil {
			p.Write([]byte(m.Text))
		}
	case "focus":
		a.focusPane(m.Pane)
		d.visited = m.Pane
	case "newTab":
		a.addTab()
	case "tab":
		a.selectTab(max(m.Number, 1))
	case "split":
		a.addPane()
	case "turn":
		a.turn()
	case "zoom":
		a.zoom()
	case "secret":
		a.toggleSecret()
	case "close":
		d.asked = a.closePane(asked)
	case "dress":
		a.mu.Lock()
		if t, _ := a.find(m.Pane); t != nil {
			t.dress(m.Text, m.Color)
		}
		a.mu.Unlock()
		a.requestDraw()
	case "ratio":
		a.mu.Lock()
		if a.active != nil && m.Ratio >= 0 && m.Ratio <= 1 {
			a.active.ratio = m.Ratio
		}
		a.mu.Unlock()
		a.requestDraw()
	}
	return nil
}

// sizePane은 앱이 정한 크기로 칸을 맞춘다. 처음 알려 준 크기면 그때부터 출력을 보낸다.
func (a *app) sizePane(key string, cols, rows int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	_, p := a.find(key)
	if p == nil || !a.desktop || cols < 1 || rows < 1 || cols > 1000 || rows > 1000 {
		return
	}
	p.Place(0, 0, cols, rows)
	a.feedOf(p).sized = true
	a.requestDraw()
}

// focusPane은 칸을 고른다. 다른 탭에 있으면 그 탭으로 옮겨 간다.
func (a *app) focusPane(key string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	t, p := a.find(key)
	if p == nil {
		return
	}
	t.focus = slices.Index(t.panes, p)
	if t != a.active {
		a.activate(t)
	}
	a.see()
	a.requestDraw()
}

// ---- 기록 찾기 ----

func (d *desk) look(m message.Action) *message.Update {
	a := d.app
	if m.Do == "find" {
		a.mu.Lock()
		unavailable, problem := a.unavailable, a.problem
		a.mu.Unlock()
		d.number = m.Search
		d.search = &search{history: a.history, unavailable: unavailable, problem: problem,
			view: view(min(max(m.View, 0), int(viewCount)-1)), word: m.Text, session: m.Session}
		d.search.find()
		return &message.Update{Found: d.search.result(d.number)}
	}

	s := d.search
	if s == nil || m.Search != d.number || m.Number < 0 || m.Number >= s.count() {
		return nil // 화면이 새 목록을 받기 전에 누른 것이다
	}
	s.chosen, s.err = m.Number, nil
	r := &message.Record{Search: m.Search, Number: m.Number}
	switch m.Do {
	case "read":
		if s.view != viewSessions {
			r.Text, s.err = s.read(s.found[s.chosen])
		}
		if id := s.chosenSession(); id != 0 && s.err == nil {
			r.Size, s.err = s.history.SessionSize(id)
		}
	case "delete":
		if s.view != viewSessions {
			s.err = s.history.Delete(s.found[s.chosen])
		}
	case "deleteSession":
		if id := s.chosenSession(); id != 0 {
			s.err = s.history.DeleteSession(id)
		}
	case "again":
		if s.view != viewSessions {
			r.Problem = a.again(s.found[s.chosen])
			r.Close = r.Problem == ""
		}
	}
	if s.err != nil {
		r.Problem = s.err.Error()
	}
	return &message.Update{Record: r}
}

func (a *app) again(e history.Entry) (problem string) {
	a.mu.Lock()
	later, problem := a.doAgain(e)
	a.mu.Unlock()
	a.requestDraw()
	if later != nil {
		later()
	}
	return desktopKeys.Replace(problem)
}

// result는 찾은 기록을 앱에 보낼 모양으로 바꾼다.
func (s *search) result(number int) *message.Found {
	found := &message.Found{Search: number, Rows: []message.Row{}}
	if s.err != nil {
		found.Error = s.err.Error()
		return found
	}
	found.Size = size(s.bytes)
	for _, e := range s.found {
		row := message.Row{Kind: "turn", Time: e.Time().Format(timeFormat), Result: result(e), Folder: directory(e), Session: session(e)}
		if e.Command != nil {
			row.Kind, row.Title = "command", e.Command.Text
			row.Failed = e.Command.Exited && e.Command.ExitCode != 0
		} else {
			row.Title = e.Turn.Question
		}
		found.Rows = append(found.Rows, row)
	}
	for _, summary := range s.sessions {
		found.Rows = append(found.Rows, sessionRow(summary))
	}
	return found
}

func sessionRow(s history.Summary) message.Row {
	title := s.Command
	if s.Question != "" {
		title = s.Question
	}
	return message.Row{Kind: "session", Title: title, Time: s.StartedAt.Format(timeFormat),
		Result: fmt.Sprintf("명령 %d · 대화 %d", s.Commands, s.Turns), Folder: s.Directory, Session: s.ID}
}
