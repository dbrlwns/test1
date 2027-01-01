// Package claude는 칸에서 켠 Claude Code와 나눈 대화를 서버에 알린다.
//
// Claude Code에는 정해진 순간에 다른 프로그램을 불러 주는 훅이 있다. 서버가 Install로 훅 설정을 만들어 두면,
// hooks.zsh가 claude를 그 설정과 함께 실행한다. Claude Code는 질문을 받았을 때, 답변이 끝났을 때, 허락을
// 기다릴 때, 오류로 멈췄을 때, 사용자가 중단했을 때, 지난 대화를 이어서 켰을 때, 꺼질 때 "ttyl-hook hook <기록 폴더>"를 부르고,
// 그러면 Hook이 서버에 그 내용을 보낸다. 윈도우에서는 hooks.zsh 대신 hooks.ps1이 같은 일을 한다.
package claude

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"ttyl/internal/message"
)

// 훅이 끝날 때까지 Claude가 기다리므로, 서버가 답하지 않으면 이만큼만 기다리고 포기한다.
const hookTimeout = 3 * time.Second

// Install은 훅이 부를 프로그램과 훅 설정을 dir에 놓고, 설정 파일의 경로를 알려 준다.
//
// 지금 실행 파일을 그대로 부르게 하지 않고 사본을 둔다. go run으로 만든 파일은 사라질 수 있고,
// 새 버전을 깔아도 서버는 옛 코드로 돌기 때문에, 서버와 같은 코드로 된 파일이 있어야 한다.
func Install(dir string) (settings string, err error) {
	program, err := os.Executable()
	if err != nil {
		return "", err
	}
	source, err := os.Open(program)
	if err != nil {
		return "", err
	}
	defer source.Close()
	hook := HookPath(dir)
	os.Remove(strings.Replace(hook, "ttyl-hook", "exgo-hook", 1)) // 이름이 exGo였을 때 놓은 것
	if err := replace(hook, 0o700, source); err != nil {
		return "", err
	}

	type command struct {
		Type    string   `json:"type"`
		Command string   `json:"command"`
		Args    []string `json:"args,omitempty"` // 있으면 셸을 거치지 않고 Command를 바로 실행한다
		Timeout int      `json:"timeout"`        // 초
	}
	type group struct {
		Matcher string    `json:"matcher,omitempty"` // 비어 있으면 늘 부른다
		Hooks   []command `json:"hooks"`
	}
	commands := []command{{Type: "command", Command: quote(hook) + " hook " + quote(dir), Timeout: 5}}
	if runtime.GOOS == "windows" { // 사람마다 Git Bash나 PowerShell로 다르게 실행돼서, 셸을 거치지 않는다
		commands[0].Command, commands[0].Args = hook, []string{"hook", dir}
	}
	run := []group{{Hooks: commands}}
	text, err := json.MarshalIndent(map[string]any{
		"hooks": map[string][]group{
			"UserPromptSubmit": run, "Stop": run, "PermissionRequest": run, "StopFailure": run, "Interrupt": run,
			// 새로 켰을 때는 받지 않는다. 질문하기 전에는 이어 갈 대화가 없다.
			"SessionStart": {{Matcher: "resume", Hooks: commands}},
		},
	}, "", "  ")
	if err != nil {
		return "", err
	}
	settings = filepath.Join(dir, "claude.json")
	return settings, replace(settings, 0o600, strings.NewReader(string(text)))
}

// HookPath는 Install이 dir에 놓는, 훅이 부를 프로그램의 자리다.
func HookPath(dir string) string {
	if runtime.GOOS == "windows" {
		return filepath.Join(dir, "ttyl-hook.exe") // 이름이 .exe로 끝나야 실행된다
	}
	return filepath.Join(dir, "ttyl-hook")
}

// replace는 파일을 따로 다 쓴 다음 한 번에 바꿔 놓는다. 다른 프로그램이 쓰다 만 파일을 읽지 않게 한다.
func replace(path string, mode os.FileMode, content io.Reader) error {
	file, err := os.CreateTemp(filepath.Dir(path), "new-")
	if err != nil {
		return err
	}
	_, err = io.Copy(file, content)
	if err = errors.Join(err, file.Chmod(mode), file.Close()); err != nil {
		os.Remove(file.Name())
		return err
	}
	return os.Rename(file.Name(), path)
}

// quote는 셸이 글자 그대로 읽게 한다. 기록 폴더의 이름에는 빈칸이 있다.
func quote(text string) string {
	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
}

// Hook은 Claude Code가 input으로 준 소식을 서버에 보낸다. 저장하지 못해도 Claude를 방해하면 안 되므로,
// 오류를 돌려주거나 화면에 쓰지 않고 dir의 기록 파일(server.log)에만 남긴다.
func Hook(dir string, input io.Reader) {
	if err := report(dir, input); err != nil {
		log, openErr := os.OpenFile(message.LogPath(dir), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if openErr != nil {
			return
		}
		defer log.Close()
		fmt.Fprintln(log, "Claude 대화를 저장하지 못했어요:", err)
	}
}

func report(dir string, input io.Reader) error {
	news, err := parse(input)
	if err != nil {
		return err
	}
	news.Pane = os.Getenv(message.PaneKey)
	conn, err := net.DialTimeout("unix", message.SocketPath(dir), hookTimeout)
	if err != nil {
		return err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(hookTimeout))
	server := message.NewLink(conn)
	if err := server.Send(message.Request{Claude: news}, hookTimeout); err != nil {
		return err
	}
	// 저장을 마칠 때까지 기다린다. 그래야 질문보다 답변이 먼저 저장되는 일이 없다.
	return server.Receive(&message.Reply{})
}

func parse(input io.Reader) (*message.Claude, error) {
	var event struct {
		Name      string `json:"hook_event_name"`
		SessionID string `json:"session_id"`
		PromptID  string `json:"prompt_id"`
		Directory string `json:"cwd"`
		Prompt    string `json:"prompt"`
		Answer    string `json:"last_assistant_message"`
		Tool      string `json:"tool_name"`
	}
	text, err := io.ReadAll(input)
	if err != nil {
		return nil, err
	}
	// 윈도우의 PowerShell 5.1은 Claude가 콘솔을 UTF-8로 바꿔 둔 뒤에는, 보내는 글의 맨 앞에 UTF-8이라는 표시(BOM)를 붙인다.
	if err := json.Unmarshal(bytes.TrimPrefix(text, []byte("\ufeff")), &event); err != nil {
		return nil, err
	}
	stored := event.Name == "UserPromptSubmit" || event.Name == "Stop"
	if stored && event.PromptID == "" { // 짝을 모르면 시크릿 모드에서 물은 답변이 다른 질문에 붙을 수 있다.
		return nil, errors.New("질문 번호가 없어요. Claude Code를 새 버전으로 바꿔 주세요")
	}
	news := &message.Claude{Conversation: event.SessionID, Prompt: event.PromptID, Directory: event.Directory}
	switch event.Name {
	case "UserPromptSubmit":
		news.Event, news.Text = message.Asked, event.Prompt
	case "Stop":
		news.Event, news.Text = message.Answered, event.Answer
	case "PermissionRequest":
		news.Event, news.Tool = message.Waiting, event.Tool
	case "StopFailure":
		news.Event = message.Failed
	case "Interrupt":
		news.Event = message.Stopped
	case "SessionEnd": // hooks.ps1이 보낸다
		news.Event = message.Closed
	case "SessionStart":
		news.Event = message.Resumed
	default:
		return nil, fmt.Errorf("모르는 훅이에요: %q", event.Name)
	}
	return news, nil
}
