package server

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"exgo/internal/pane"
)

// layoutDelay는 무언가 바뀐 뒤 배치를 적어 두기까지 기다리는 시간이다. 컴퓨터를 끌 때는 칸 안의 Claude가
// 서버보다 먼저 꺼질 수 있어서, 바로 적으면 대화가 없는 배치가 남는다.
const layoutDelay = 2 * time.Second

// restoredGreeting은 지난번 배치를 되살렸을 때, resumeGreeting은 그중에 이어 갈 대화도 있을 때 나온다.
const (
	restoredGreeting = "지난번에 쓰던 탭과 폴더를 다시 열었어요. 실행 중이던 명령은 끝났어요."
	resumeGreeting   = "지난번 탭을 다시 열었어요. Claude 대화는 그 칸에서 Enter를 누르면 이어져요."
)

// savedLayout은 서버가 갑자기 꺼져도 되살릴 수 있게 파일에 적어 두는 배치다. 화면의 글자는 적지 않는다.
type savedLayout struct {
	Active int        `json:"active"` // 보고 있던 탭
	Tabs   []savedTab `json:"tabs"`
}

type savedTab struct {
	Panes   []savedPane `json:"panes"`
	Focus   int         `json:"focus"`
	Stacked bool        `json:"stacked"`
	Ratio   float64     `json:"ratio"`
	Zoomed  bool        `json:"zoomed"`
	Title   string      `json:"title,omitempty"` // 사용자가 지은 이름과 고른 색
	Color   string      `json:"color,omitempty"`
}

// savedPane은 칸 하나다. 시크릿 모드인 칸은 시크릿이라는 것만 적고, 폴더와 대화는 비워 둔다.
type savedPane struct {
	Folder       string `json:"folder"`
	Conversation string `json:"conversation"` // 켜져 있던 Claude의 대화 번호
	Private      bool   `json:"private"`
}

func layoutPath(dir string) string { return filepath.Join(dir, "layout.json") }

// saveLayout은 지금 배치를 적어 둔다. 지난번에 적은 것과 같으면 아무 일도 하지 않는다.
// serve의 반복문만 부른다. 실패해도 셸은 쓸 수 있으므로 server.log에만 남긴다.
func (a *app) saveLayout() {
	a.mu.Lock()
	if a.active == nil { // 모든 칸이 닫혔다. 곧 forgetLayout이 지운다.
		a.mu.Unlock()
		return
	}
	var saved savedLayout
	for i, t := range a.tabs {
		if t == a.active {
			saved.Active = i
		}
		tab := savedTab{Focus: t.focus, Stacked: t.stacked, Ratio: t.ratio, Zoomed: t.zoomed, Title: t.title, Color: t.color}
		for _, p := range t.panes {
			if p.Private() {
				tab.Panes = append(tab.Panes, savedPane{Private: true})
			} else {
				// 되살린 다음 아직 이어 가지 않은 대화도, 다시 꺼졌을 때 잃지 않게 적는다.
				tab.Panes = append(tab.Panes, savedPane{Folder: p.Folder(), Conversation: cmp.Or(p.Conversation(), p.Offered)})
			}
		}
		saved.Tabs = append(saved.Tabs, tab)
	}
	a.mu.Unlock()

	text, err := json.Marshal(saved)
	if err != nil || string(text) == a.savedLayout {
		return
	}
	a.savedLayout = string(text) // 실패해도 적어 둔다. 그래야 같은 오류가 끝없이 남지 않는다.
	// 따로 다 쓴 다음 한 번에 바꿔 놓는다. 쓰다가 꺼져도 지난번 배치가 남는다.
	unfinished := layoutPath(a.dir) + ".new"
	err = os.WriteFile(unfinished, text, 0o600)
	if err == nil {
		err = os.Rename(unfinished, layoutPath(a.dir))
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "배치를 적어 두지 못했어요:", err)
	}
}

// forgetLayout은 사용자가 모든 칸을 닫았을 때 부른다. 다음에는 칸 하나로 새로 시작한다.
func (a *app) forgetLayout() {
	if err := os.Remove(layoutPath(a.dir)); err != nil && !errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(os.Stderr, "적어 둔 배치를 지우지 못했어요:", err)
	}
}

// readLayout은 적어 둔 배치를 읽는다. 없거나, 읽을 수 없거나, 말이 안 되는 내용이면 false다.
func readLayout(dir string) (saved savedLayout, ok bool) {
	text, err := os.ReadFile(layoutPath(dir))
	if err != nil || json.Unmarshal(text, &saved) != nil {
		return saved, false
	}
	if len(saved.Tabs) == 0 || len(saved.Tabs) > maxTabs || saved.Active < 0 || saved.Active >= len(saved.Tabs) {
		return saved, false
	}
	for _, t := range saved.Tabs {
		if len(t.Panes) == 0 || len(t.Panes) > maxPanes || t.Focus < 0 || t.Focus >= len(t.Panes) || t.Ratio < 0 || t.Ratio > 1 {
			return saved, false
		}
	}
	return saved, true
}

// restore는 적어 둔 배치대로 탭과 칸을 연다. 하나라도 열지 못하면 연 것을 닫고 오류를 돌려준다.
// Claude를 켜 둔 칸에는 대화를 이어 가는 명령을 적어 두기만 한다. 여러 대화가 한꺼번에 켜지면 놀랄 수 있다.
func (a *app) restore(saved savedLayout) error {
	type opened struct {
		pane   *pane.Pane
		folder string
	}
	var all []opened
	resuming := false
	for _, s := range saved.Tabs {
		t := &tab{focus: s.Focus, stacked: s.Stacked, ratio: s.Ratio, zoomed: s.Zoomed && len(s.Panes) == maxPanes}
		t.dress(s.Title, s.Color)
		for _, sp := range s.Panes {
			folder := sp.Folder
			if folder == "" {
				folder = a.directory
			}
			p, err := pane.New(a.cols, a.rows-1, folder, a.hooks) // 크기는 아래의 layout이 맞춘다
			if err != nil {
				for _, o := range all {
					o.pane.Hangup()
					go o.pane.Close()
				}
				a.tabs = nil
				return err
			}
			p.SetPrivate(sp.Private)
			if command := resumeCommand(sp.Conversation); command != "" {
				p.Prepare(command)
				p.Offered, resuming = sp.Conversation, true
			}
			t.panes = append(t.panes, p)
			all = append(all, opened{p, folder})
		}
		a.tabs = append(a.tabs, t)
	}
	a.activate(a.tabs[saved.Active])
	a.layout()
	for _, o := range all {
		go a.watch(o.pane, o.folder)
	}
	if a.greeting == "" { // 기록에 문제가 있다는 말이 더 급하다
		a.greeting = restoredGreeting
		if resuming {
			a.greeting = resumeGreeting
		}
	}
	return nil
}
