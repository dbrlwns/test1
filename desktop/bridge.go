package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"ttyl/internal/client"
	"ttyl/internal/message"
)

const (
	sendTimeout = 5 * time.Second
	// 서버가 이만큼 답하지 않으면, 데스크톱 앱을 모르는 옛 서버로 본다.
	answerTimeout = 5 * time.Second
)

const oldServer = "뒤에서 돌고 있는 ttyl이 옛 버전이라 이 앱과 이어지지 않아요. 터미널에서 ttyl을 켜서 모든 칸을 닫은 다음 다시 접속하세요."

// bridge는 서버와 화면 사이에서 소식을 전한다. 내용은 거의 들여다보지 않는다.
type bridge struct {
	dir      string
	app      *application.App
	window   *application.WebviewWindow
	notifier *notifications.NotificationService // 알림을 쓸 수 없으면 nil

	asking sync.Once

	mu     sync.Mutex
	next   int                    // 다음에 처리할 메시지의 번호
	early  map[int]message.Action // 차례보다 먼저 온 메시지
	server *message.Link          // 접속하지 않았으면 nil
}

// hear는 화면이 보낸 메시지를 받는다. Wails는 메시지마다 고루틴을 따로 띄워서 순서가 바뀔 수 있다.
// 그러면 빨리 친 글자가 뒤섞이므로, 화면이 붙인 번호대로 처리한다.
func (b *bridge) hear(text string) {
	var m struct {
		Order  int            `json:"order"`
		Action message.Action `json:"action"`
	}
	if err := json.Unmarshal([]byte(text), &m); err != nil {
		fmt.Fprintln(os.Stderr, "화면이 보낸 것을 읽지 못했어요:", err)
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if m.Order == 0 { // 화면을 처음 열었거나 새로 고쳤다
		b.next, b.early = 0, map[int]message.Action{}
	}
	b.early[m.Order] = m.Action
	for {
		action, ok := b.early[b.next]
		if !ok {
			return
		}
		delete(b.early, b.next)
		b.next++
		b.do(action)
	}
}

func (b *bridge) do(m message.Action) {
	switch m.Do {
	case "connect":
		b.asking.Do(func() { go b.askToNotify() })
		if err := b.connect(); err != nil {
			b.tell("goodbye", err.Error())
		}
	case "open": // 셸의 출력에 든 주소다. 다른 앱을 여는 주소까지 열어 주면 안 된다.
		if strings.HasPrefix(m.Text, "https://") || strings.HasPrefix(m.Text, "http://") {
			b.app.Browser.OpenURL(m.Text)
		}
	case "fonts":
		go func() { b.tell("fonts", fontFamilies()) }()
	case "copy":
		b.app.Clipboard.SetText(m.Text)
	default:
		if b.server != nil {
			b.server.Send(message.Request{Action: &m}, sendTimeout) // 끊겼으면 receive가 알린다
		}
	}
}

func (b *bridge) connect() error {
	if b.server != nil {
		b.server.Close()
		b.server = nil
	}
	conn, err := client.Connect(b.dir, 80, 24) // 칸의 크기는 화면이 곧 알려 준다
	if err != nil {
		return err
	}
	server := message.NewLink(conn)
	if err := server.Send(message.Request{Action: &message.Action{Do: "join"}}, sendTimeout); err != nil {
		conn.Close()
		return err
	}
	b.server = server
	go b.receive(server)
	return nil
}

// receive는 연결이 끝날 때까지 서버가 보낸 것을 화면에 전한다.
func (b *bridge) receive(server *message.Link) {
	defer server.Close()
	server.SetReadDeadline(time.Now().Add(answerTimeout))
	answered := false
	for {
		var r message.Reply
		if err := server.Receive(&r); err != nil {
			b.mu.Lock()
			current := b.server == server
			b.mu.Unlock()
			switch {
			case !current: // 다시 접속하느라 닫은 옛 연결이다
			case !answered:
				b.tell("goodbye", oldServer)
			default:
				b.tell("goodbye", "서버와 연결이 끊겼어요.")
			}
			return
		}
		if !answered {
			answered = true
			server.SetReadDeadline(time.Time{})
		}
		switch {
		case r.Done:
			b.app.Quit()
			return
		case r.Goodbye != "":
			b.tell("goodbye", strings.TrimSpace(r.Goodbye))
			return
		case r.Update != nil:
			b.notify(r.Update.News)
			r.Update.News = nil
			b.tell("update", r.Update)
		}
	}
}

// tell은 화면에 소식을 전한다. 받는 곳은 frontend/bridge.js다.
func (b *bridge) tell(kind string, content any) {
	text, err := json.Marshal(content)
	if err != nil {
		fmt.Fprintln(os.Stderr, "화면에 보낼 것을 만들지 못했어요:", err)
		return
	}
	b.window.ExecJS(fmt.Sprintf("window.ttyl.receive(%q, %s)", kind, text))
}

// drop은 칸에 끌어다 놓은 파일을 화면에 알린다. 경로를 셸에 맞게 적는 일은 frontend/drop.js가 한다.
func (b *bridge) drop(c *application.WindowEventContext) {
	target := c.DropTargetDetails()
	if target == nil || len(c.DroppedFiles()) == 0 {
		return
	}
	b.window.Focus() // 끌어 온 앱이 앞에 있다. 이어서 바로 입력할 수 있게 한다
	b.tell("drop", map[string]any{"pane": target.Attributes["data-file-drop-target"], "paths": c.DroppedFiles()})
}

// notify는 앱을 보고 있지 않을 때 Claude의 소식을 컴퓨터의 알림으로 보여 준다.
func (b *bridge) notify(news []message.News) {
	if b.notifier == nil || b.window.IsFocused() {
		return
	}
	for _, n := range news {
		err := b.notifier.SendNotification(notifications.NotificationOptions{
			ID: n.Pane, Title: n.Tab, Body: n.Text, Data: map[string]any{"pane": n.Pane},
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, "알림을 보내지 못했어요:", err)
		}
	}
}

// askToNotify는 알림을 보내도 되는지 컴퓨터에 묻고, 알림을 누르면 그 칸을 보여 주게 한다.
func (b *bridge) askToNotify() {
	if b.notifier == nil {
		return
	}
	b.notifier.OnNotificationResponse(func(r notifications.NotificationResult) {
		b.window.Show()
		b.window.Focus()
		if pane, ok := r.Response.UserInfo["pane"].(string); ok {
			b.tell("show", pane)
		}
	})
	if _, err := b.notifier.RequestNotificationAuthorization(); err != nil {
		fmt.Fprintln(os.Stderr, "알림을 쓸 수 없어요:", err)
	}
}
