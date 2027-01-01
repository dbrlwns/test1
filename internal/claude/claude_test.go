package claude

import (
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"ttyl/internal/message"
)

// Install이 놓는 훅은 지금 실행 파일의 사본이다. 테스트에서는 이 테스트 파일이 훅으로 불린다.
func TestMain(m *testing.M) {
	if len(os.Args) == 3 && os.Args[1] == "hook" {
		Hook(os.Args[2], os.Stdin)
		return
	}
	os.Exit(m.Run())
}

// install은 이름에 빈칸과 따옴표가 있는 폴더에 훅을 놓고, Claude Code가 부를 명령을 설정 파일에서 읽는다.
func install(t *testing.T, event string) (dir, command string) {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "ex'go test") // t.TempDir은 소켓 경로로 쓰기에 너무 길다
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	path, err := Install(dir)
	if err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var settings struct {
		Hooks map[string][]struct{ Hooks []struct{ Command string } }
	}
	if err := json.Unmarshal(text, &settings); err != nil {
		t.Fatal(err)
	}
	return dir, settings.Hooks[event][0].Hooks[0].Command
}

func run(t *testing.T, command, input string) {
	t.Helper()
	hook := exec.Command("/bin/sh", "-c", command)
	hook.Env = append(os.Environ(), message.PaneKey+"=pane")
	hook.Stdin = strings.NewReader(input)
	// 훅이 실패로 끝나거나 무언가 출력하면 Claude의 대화에 끼어든다.
	if output, err := hook.CombinedOutput(); err != nil || len(output) > 0 {
		t.Errorf("훅은 말없이 성공해야 하는데 출력 %q, 오류 %v", output, err)
	}
}

func TestHookReachesServer(t *testing.T) {
	dir, command := install(t, "Stop")
	listener, err := net.Listen("unix", message.SocketPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	received := make(chan *message.Claude, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		link := message.NewLink(conn)
		var r message.Request
		link.Receive(&r)
		link.Send(message.Reply{}, 0)
		received <- r.Claude
	}()
	run(t, command, `{"hook_event_name":"Stop","session_id":"talk","prompt_id":"p","cwd":"/work","last_assistant_message":"답\n변"}`)
	want := message.Claude{Pane: "pane", Event: message.Answered, Conversation: "talk", Prompt: "p", Directory: "/work", Text: "답\n변"}
	if got := <-received; got == nil || *got != want {
		t.Errorf("서버가 받은 소식이 %+v, 기대한 값 %+v", got, want)
	}
}

// 서버가 없거나 알 수 없는 입력이 와도 Claude를 방해하지 않고, 이유를 남겨야 한다.
func TestHookNeverDisturbsClaude(t *testing.T) {
	dir, command := install(t, "UserPromptSubmit")
	for _, input := range []string{`{"hook_event_name":"UserPromptSubmit","prompt_id":"p","prompt":"질문"}`, `{}`, `엉터리`} {
		run(t, command, input)
	}
	log, err := os.ReadFile(filepath.Join(dir, "server.log"))
	if err != nil || strings.Count(string(log), "저장하지 못했어요") != 3 {
		t.Errorf("실패한 이유 세 개가 남아야 하는데 %q(오류 %v)", log, err)
	}
}

// 허락을 기다리거나 오류로 멈췄다는 소식에는 질문 번호가 없어도 된다. 저장하지 않기 때문이다.
func TestParse(t *testing.T) {
	for input, want := range map[string]message.Event{
		`{"hook_event_name":"PermissionRequest","tool_name":"Bash"}`:                            message.Waiting,
		`{"hook_event_name":"StopFailure","error":"rate_limit","last_assistant_message":"..."}`: message.Failed,
		`{"hook_event_name":"SessionStart","source":"resume","session_id":"talk"}`:              message.Resumed,
		`{"hook_event_name":"Interrupt","reason":"stop"}`:                                       message.Stopped,
		"\ufeff" + `{"hook_event_name":"SessionEnd"}`:                                           message.Closed, // PowerShell 5.1이 보내는 모양
	} {
		news, err := parse(strings.NewReader(input))
		if err != nil || news.Event != want || news.Text != "" || (news.Tool != "") != (want == message.Waiting) {
			t.Errorf("%s를 읽은 결과가 %+v(오류 %v)", input, news, err)
		}
	}
	if _, err := parse(strings.NewReader(`{"hook_event_name":"Stop"}`)); err == nil {
		t.Error("저장할 소식에 질문 번호가 없으면 받지 않아야 한다")
	}
}
