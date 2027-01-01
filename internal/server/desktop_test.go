package server

import (
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"charm.land/cvt"

	"ttyl/internal/history"
	"ttyl/internal/message"
)

// desktop은 데스크톱 앱을 흉내 낸다. 칸마다 xterm.js 대신 화면 표를 둔다.
type desktop struct {
	t       *testing.T
	link    *message.Link
	state   message.State
	screens map[string]*cvt.Emulator
	fresh   int // 화면을 통째로 받은 횟수
	news    []message.News
	last    message.Update
	goodbye message.Reply
}

func startServe(t *testing.T, a *app) (path string) {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "ttyl")
	if err != nil {
		t.Fatal(err)
	}
	path = message.SocketPath(dir)
	listener, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	joined, left := make(chan *message.Link), make(chan *message.Link, 8)
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go listen(message.NewLink(conn), a, joined, left)
		}
	}()
	go serve(a, joined, left)
	t.Cleanup(func() { // startOne이 칸을 닫기 전에 불린다. 서버는 그 뒤에 끝난다.
		listener.Close()
		os.RemoveAll(dir)
	})
	return path
}

func openDesktop(t *testing.T, path string) *desktop {
	t.Helper()
	conn, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	d := &desktop{t: t, link: message.NewLink(conn), screens: map[string]*cvt.Emulator{}}
	d.do(message.Action{Do: "join"})
	d.until("탭이 와야 한다", func() bool { return len(d.state.Tabs) > 0 })
	return d
}

func (d *desktop) do(m message.Action) {
	d.t.Helper()
	if err := d.link.Send(message.Request{Action: &m}, time.Second); err != nil {
		d.t.Fatal(err)
	}
}

// until은 ok가 참이 될 때까지 서버가 보내는 것을 받는다. 앱처럼 새 칸을 보면 크기를 알려 주고, 다 그리면 답한다.
func (d *desktop) until(what string, ok func() bool) {
	d.t.Helper()
	d.link.SetReadDeadline(time.Now().Add(8 * time.Second))
	for !ok() {
		var r message.Reply
		if err := d.link.Receive(&r); err != nil {
			d.t.Fatalf("%s: %v", what, err)
		}
		if r.Goodbye != "" {
			d.goodbye = r
			continue
		}
		d.last = *r.Update
		d.news = append(d.news, r.Update.News...)
		if r.Update.State != nil {
			d.state = *r.Update.State
			for _, tab := range d.state.Tabs {
				for _, p := range tab.Panes {
					if d.screens[p.Key] == nil {
						d.screens[p.Key] = cvt.NewEmulator(60, 10)
						d.do(message.Action{Do: "size", Pane: p.Key, Cols: 60, Rows: 10})
					}
				}
			}
		}
		for _, o := range r.Update.Output {
			if o.Fresh {
				d.fresh++
				d.screens[o.Pane] = cvt.NewEmulator(60, 10)
			}
			d.screens[o.Pane].Write(o.Data)
		}
		if len(r.Update.Output) > 0 {
			d.do(message.Action{Do: "ready"})
		}
	}
}

func (d *desktop) focused() string {
	tab := d.state.Tabs[d.state.Active]
	return tab.Panes[tab.Focus].Key
}

func (d *desktop) see(text string) {
	d.t.Helper()
	d.until(text+"가 보여야 한다", func() bool { return strings.Contains(d.screens[d.focused()].Render(), text) })
}

func TestDesktop(t *testing.T) {
	a := startZsh(t)
	path := startServe(t, a)
	a.addTab() // 앱이 접속하기 전부터 돌던 칸도 보여야 한다
	a.send([]byte("echo be''fore\r"))
	waitFor(t, "먼저 출력해야 한다", func() bool { return recorded(t, a, "echo be''fore").Exited })

	d := openDesktop(t, path)
	if len(d.state.Tabs) != 2 || len(d.state.Tabs[0].Panes) != 2 || d.state.Active != 1 {
		t.Fatalf("처음 받은 모습이 %+v", d.state)
	}
	d.see("before")
	d.do(message.Action{Do: "input", Pane: d.focused(), Text: "echo 한''글\r"})
	d.see("한글")
	if width := a.focused().Screen.Width(); width != 60 {
		t.Errorf("칸의 너비가 %d, 앱이 정한 값은 60", width)
	}

	d.do(message.Action{Do: "split"})
	d.until("칸이 나뉘어야 한다", func() bool { return len(d.state.Tabs[1].Panes) == 2 })
	d.do(message.Action{Do: "split"})
	d.until("단축키는 앱의 것으로 알려야 한다", func() bool { return strings.Contains(d.state.Notice, "⌘T") })
	d.do(message.Action{Do: "ratio", Ratio: 0.3})
	d.do(message.Action{Do: "zoom"})
	d.until("크게 봐야 한다", func() bool { return d.state.Tabs[1].Zoomed && d.state.Tabs[1].Ratio == 0.3 })
	left := d.state.Tabs[0].Panes[0].Key
	d.do(message.Action{Do: "focus", Pane: left})
	d.until("다른 탭의 칸을 고르면 옮겨 가야 한다", func() bool { return d.state.Active == 0 && d.focused() == left })

	// 실행 중인 칸은 한 번 물어본 다음 닫는다.
	d.do(message.Action{Do: "input", Pane: left, Text: "/bin/sleep 100\r"})
	d.until("명령이 실행돼야 한다", func() bool { return strings.Contains(d.state.Tabs[0].Name, "sleep") })
	d.do(message.Action{Do: "close"})
	d.until("물어봐야 한다", func() bool { return strings.Contains(d.state.Notice, "⌘W") })
	d.do(message.Action{Do: "close"})
	d.until("닫혀야 한다", func() bool { return len(d.state.Tabs[0].Panes) == 1 })

	// 보고 있는 탭의 소식도 앱에는 알린다. 앱 창이 뒤에 가려져 있을 수 있다.
	a.hearClaude(&message.Claude{Pane: d.focused(), Event: message.Waiting})
	d.until("소식이 와야 한다", func() bool { return len(d.news) == 1 && d.news[0].Waiting })

	// 터미널 창이 접속하면 앱은 끊기고, 칸의 크기는 터미널에 맞춘다.
	conn, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	terminal := message.NewLink(conn)
	terminal.Send(message.Request{Cols: 90, Rows: 30}, time.Second)
	d.until("앱은 작별 인사를 받아야 한다", func() bool { return d.goodbye.Goodbye == takeText && !d.goodbye.Done })
	var r message.Reply
	if err := terminal.Receive(&r); err != nil || len(r.Draw) == 0 {
		t.Fatalf("터미널 창에는 합친 그림이 와야 한다(오류 %v)", err)
	}
	waitFor(t, "칸이 터미널 창에 맞아야 한다", func() bool {
		a.mu.Lock()
		defer a.mu.Unlock()
		return a.focused().Screen.Width() == 90
	})
}

// 출력이 쏟아져도 마지막 화면이 맞아야 하고, 앱이 답하지 않는 동안 끝없이 쌓이면 안 된다.
func TestDesktopFlood(t *testing.T) {
	a := startZsh(t)
	d := openDesktop(t, startServe(t, a))
	key := d.focused()
	atPrompt(t, a, a.focused())
	d.see("%")
	before := d.fresh
	a.mu.Lock()
	a.ready = false // 앱이 아직 그리는 중이다
	a.mu.Unlock()
	d.do(message.Action{Do: "input", Pane: key, Text: "/usr/bin/seq 300000; echo fin''ished\r"})
	waitFor(t, "앱을 기다리지 않고 끝나야 한다", func() bool { return recorded(t, a, "/usr/bin/seq 300000; echo fin''ished").Exited })
	a.mu.Lock()
	if waiting := len(a.feeds[key].pending); waiting > feedLimit {
		t.Errorf("보내지 못한 출력이 %d바이트 쌓였다", waiting)
	}
	a.mu.Unlock()
	d.do(message.Action{Do: "ready"})
	d.see("finished")
	if d.fresh == before {
		t.Error("너무 많이 밀렸으면 화면을 통째로 보내야 한다")
	}
	a.mu.Lock()
	want := a.focused().Screen.Render()
	a.mu.Unlock()
	if got := d.screens[key].Render(); got != want {
		t.Errorf("앱의 화면이\n%s\n서버의 화면이\n%s", got, want)
	}
}

func TestDesktopSearch(t *testing.T) {
	a, ids := startSearch(t)
	a.search = nil
	d := openDesktop(t, startServe(t, a))
	find := func(m message.Action) []message.Row {
		t.Helper()
		m.Do = "find"
		d.do(m)
		d.until("결과가 와야 한다", func() bool { return d.last.Found != nil && d.last.Found.Search == m.Search })
		return d.last.Found.Rows
	}
	pick := func(m message.Action) message.Record {
		t.Helper()
		d.last = message.Update{}
		d.do(m)
		d.until("답이 와야 한다", func() bool { return d.last.Record != nil })
		return *d.last.Record
	}
	if rows := find(message.Action{Search: 1}); len(rows) != 5 || rows[0].Title != "last" || rows[1].Kind != "turn" {
		t.Fatalf("찾은 기록이 %+v", rows)
	}
	if rows := find(message.Action{Search: 2, View: int(viewSessions)}); len(rows) != 2 || rows[1].Title != "needle" || rows[1].Session != ids[0] {
		t.Fatalf("찾은 세션이 %+v", rows)
	}
	if rows := find(message.Action{Search: 3, Session: ids[0]}); len(rows) != 3 || rows[0].Title != "first" {
		t.Fatalf("세션의 기록이 %+v", rows)
	}
	if r := pick(message.Action{Do: "read", Search: 3, Number: 1}); !strings.Contains(r.Text, "needle") || r.Size != 3 {
		t.Errorf("읽은 기록이 %+v", r)
	}
	d.do(message.Action{Do: "delete", Search: 2, Number: 0}) // 옛 목록에서 누른 것은 무시해야 한다
	d.do(message.Action{Do: "delete", Search: 3, Number: 99})
	if r := pick(message.Action{Do: "delete", Search: 3, Number: 0}); r.Problem != "" {
		t.Errorf("지우지 못했다: %s", r.Problem)
	}
	if rows := find(message.Action{Search: 4}); len(rows) != 4 || recorded(t, a, "first").ID != 0 {
		t.Errorf("하나만 지워져야 하는데 남은 것이 %+v", rows)
	}
	if err := a.history.Ask(&history.Turn{Conversation: "a;b", Prompt: "2", Question: "이상한 번호", AskedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	find(message.Action{Search: 5, Text: "이상한"})
	if r := pick(message.Action{Do: "again", Search: 5, Number: 0}); r.Close || r.Problem == "" {
		t.Errorf("이을 수 없으면 이유를 알려야 하는데 %+v", r)
	}
}
