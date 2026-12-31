// exGo의 데스크톱 앱(맥, 윈도우). 서버(internal/server)는 터미널 판과 똑같은 것을 쓰고, 화면만 창으로 보여 준다.
//
//	main.go    창과 메뉴를 만든다
//	bridge.go  서버와 화면(frontend) 사이에서 소식을 전한다
//	frontend/  창 안의 화면. HTML, CSS, JavaScript
package main

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"runtime"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"exgo/internal/claude"
	"exgo/internal/message"
	"exgo/internal/server"
)

//go:embed frontend
var files embed.FS

// intercept는 윈도우가 창에 보내는 신호를 Wails보다 먼저 받는다. taskbar_windows.go가 정한다.
var intercept func(window uintptr, message uint32, wParam, lParam uintptr) (result uintptr, handled bool)

func main() {
	var err error
	switch {
	case len(os.Args) == 4 && os.Args[1] == "server": // 앱이 서버를 띄울 때만 쓴다. 터미널 판의 main.go와 같다.
		err = server.Run(os.Args[2], os.Args[3])
	case len(os.Args) == 3 && os.Args[1] == "hook":
		claude.Hook(os.Args[2], os.Stdin)
	default:
		err = run()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "오류:", err)
		os.Exit(1)
	}
}

func run() error {
	dir, err := message.DataDir()
	if err != nil {
		return err
	}
	if os.Getenv("TERM") == "" {
		likeTerminal()
	}
	frontend, err := fs.Sub(files, "frontend")
	if err != nil {
		return err
	}

	b := &bridge{dir: dir}
	options := application.Options{
		Name:              "exGo",
		Description:       "AI 에이전트를 켜 두고 쓰는 터미널",
		Assets:            application.AssetOptions{Handler: application.BundledAssetFileServer(frontend)},
		Mac:               application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		Windows:           application.WindowsOptions{WndProcInterceptor: intercept},
		RawMessageHandler: func(_ application.Window, text string, _ *application.OriginInfo) { b.hear(text) },
	}
	program, _ := os.Executable()
	if runtime.GOOS == "windows" || strings.Contains(program, ".app/Contents/MacOS/") { // 맥은 앱 꾸러미(.app)로 켰을 때만 알림을 허락한다
		b.notifier = notifications.New()
		options.Services = append(options.Services, application.NewService(b.notifier))
	}
	b.app = application.New(options)
	if runtime.GOOS == "darwin" { // 윈도우에서는 화면이 단축키를 직접 받는다(frontend/keys.js)
		b.app.Menu.Set(b.menu())
	}
	b.window = b.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "exGo",
		Width:            1100,
		Height:           720,
		MinWidth:         480,
		MinHeight:        320,
		BackgroundColour: application.NewRGB(24, 25, 28),
		Frameless:        runtime.GOOS == "windows", // 제목 줄을 없애고 탭 줄과 합친다. 창 단추는 frontend/frame.js가 만든다
		// HiddenInset은 쓰지 않는다. 맥의 도구 막대가 위쪽 클릭을 가져가서 탭을 누를 수 없다.
		Mac: application.MacWindow{TitleBar: application.MacTitleBarHidden},
	})
	return b.app.Run()
}

// likeTerminal은 Finder나 윈도우 탐색기에서 켰을 때 터미널에서 켠 것과 비슷하게 맞춘다. 서버와 셸이 이 환경을 물려받는다.
func likeTerminal() {
	os.Setenv(message.LoginKey, "1")
	if os.Getenv("LANG") == "" { // 없으면 셸과 여러 프로그램이 한글을 다루지 못한다
		os.Setenv("LANG", "ko_KR.UTF-8")
	}
	if home, err := os.UserHomeDir(); err == nil {
		os.Chdir(home)
	}
}

// menu는 맥의 메뉴다. 단축키도 여기서 정한다. 바꾸면 단축키 안내(frontend/index.html의 guide)와 윈도우의 단축키(frontend/keys.js)도 고친다. 고르면 화면(frontend/app.js의 commands)이 그 일을 한다.
func (b *bridge) menu() *application.Menu {
	menu := b.app.Menu.New()
	add := func(m *application.Menu, label, key, command string) {
		m.Add(label).SetAccelerator(key).OnClick(func(*application.Context) { b.tell("command", command) })
	}
	menu.AddRole(application.AppMenu)

	shell := menu.AddSubmenu("셸")
	add(shell, "새 탭", "Cmd+t", "newTab")
	add(shell, "칸 나누기", "Cmd+d", "split")
	add(shell, "좌우·위아래 바꾸기", "Cmd+Shift+d", "turn")
	add(shell, "칸 닫기", "Cmd+w", "close")
	shell.AddSeparator()
	add(shell, "시크릿 모드 켜고 끄기", "Cmd+Shift+p", "secret")

	menu.AddSubmenu("편집").AddRole(application.Undo).AddRole(application.Redo).
		AddRole(application.Cut).AddRole(application.Copy).AddRole(application.Paste).AddRole(application.SelectAll)

	view := menu.AddSubmenu("보기")
	add(view, "기록 찾기", "Cmd+f", "history")
	add(view, "칸 크게 보기", "Cmd+Shift+enter", "zoom")
	view.AddSeparator()
	add(view, "글자 크게", "Cmd+=", "bigger")
	add(view, "글자 작게", "Cmd+-", "smaller")
	add(view, "글자 원래 크기로", "Cmd+0", "normal")
	view.AddSeparator()
	add(view, "글꼴과 색", "Cmd+,", "settings")

	move := menu.AddSubmenu("이동")
	add(move, "다음 칸", "Cmd+]", "nextPane")
	add(move, "이전 칸", "Cmd+[", "previousPane")
	move.AddSeparator()
	for i := 1; i <= 9; i++ {
		add(move, fmt.Sprintf("%d번 탭", i), fmt.Sprintf("Cmd+%d", i), fmt.Sprintf("tab%d", i))
	}

	menu.AddSubmenu("창").AddRole(application.Minimise).AddRole(application.Zoom).AddRole(application.ToggleFullscreen)
	add(menu.AddSubmenu("도움말"), "단축키", "Cmd+/", "guide")

	for role, label := range map[application.Role]string{ // Wails가 만든 항목은 이름이 영어다
		application.About: "exGo에 대하여", application.Hide: "exGo 가리기", application.HideOthers: "다른 앱 가리기",
		application.UnHide: "모두 보기", application.Quit: "exGo 창 닫기", application.Undo: "실행 취소", application.Redo: "다시 실행",
		application.Cut: "오려두기", application.Copy: "복사", application.Paste: "붙여넣기", application.SelectAll: "모두 선택",
		application.Minimise: "최소화", application.Zoom: "확대/축소", application.ToggleFullscreen: "전체 화면",
	} {
		if item := menu.FindByRole(role); item != nil {
			item.SetLabel(label)
		}
	}
	return menu
}
