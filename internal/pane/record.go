package pane

import (
	"crypto/rand"
	_ "embed"
	"encoding/base64"
	"errors"
	"image"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"charm.land/cvt"

	"exgo/internal/history"
)

// 명령 하나에서 저장하는 출력은 마지막 2000줄 남짓이다. 더 늘리면 칸마다 메모리를 많이 쓴다.
const recordedLines = 2000

//go:embed hooks.zsh
var zshHooks []byte

// InstallHooks는 zsh가 읽을 표시 스크립트를 dir에 놓고, 그 폴더를 알려 준다.
func InstallHooks(dir string) (string, error) {
	dir = filepath.Join(dir, "zsh")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	// 다른 창이 같은 파일을 읽거나 쓰는 중일 수 있으니, 따로 다 쓴 다음 한 번에 바꿔 놓는다.
	file, err := os.CreateTemp(dir, "new-")
	if err != nil {
		return "", err
	}
	_, err = file.Write(zshHooks)
	if err = errors.Join(err, file.Close()); err != nil {
		os.Remove(file.Name())
		return "", err
	}
	return dir, os.Rename(file.Name(), filepath.Join(dir, ".zshenv"))
}

// recorder는 셸이 보내는 표시를 보고, 명령이 언제 시작해 무엇을 출력하고 어떻게 끝났는지 알아낸다.
type recorder struct {
	screen   *cvt.Emulator
	waiting  bool               // 셸이 명령을 입력받으려고 기다린다. PowerShell만 알려 준다
	watching bool               // 명령이 실행 중인지와 폴더만 알아낸다. 내용은 저장하지 않는다. PowerShell이 그렇다
	folder   string             // 셸이 마지막으로 알려 준 폴더. PowerShell만 알려 준다
	secret   string             // 이 칸의 셸만 아는 값. 출력된 글자가 표시를 흉내 내도 속지 않는다.
	running  *history.Command   // 지금 실행 중인 명령
	marking  bool               // 바로 다음에 오는 "여기부터 출력" 표시가 우리 셸의 것이다
	unsaved  []*history.Command // 시작했거나 끝나서 저장해야 하는 명령
	private  bool               // 시크릿 모드. 지금부터 하는 일은 저장하지 않는다
	hidden   bool               // 실행 중인 명령이 시크릿 모드에서 시작했다. 도중에 모드를 꺼도 저장하지 않는다
	kept     *string            // 비어 있지 않으면, 실행 중인 명령의 출력은 여기까지만 저장한다
	closing  bool               // 칸을 닫는 중이라, 셸이 끝났다고 알려도 듣지 않는다
}

func newRecorder(screen *cvt.Emulator, watching bool) *recorder {
	r := &recorder{screen: screen, watching: watching, secret: rand.Text()}
	screen.RegisterOscHandler(7717, r.mark)
	if watching {
		return r
	}
	screen.SetScrollbackSize(recordedLines)
	// 칸 안에서 접속한 다른 셸도 133 표시를 보낼 수 있다. 우리 것이 아니면 무시한다.
	screen.RegisterOscHandler(133, func([]byte) bool {
		ours := r.marking
		r.marking = false
		return !ours
	})
	return r
}

// env는 zsh가 표시 스크립트를 먼저 읽게 하는 환경 변수다.
func (r *recorder) env(hooks Hooks) []string {
	env := []string{"ZDOTDIR=" + hooks.Zsh, "EXGO_SECRET=" + r.secret, "EXGO_CLAUDE=" + hooks.Claude}
	if original, ok := os.LookupEnv("ZDOTDIR"); ok {
		env = append(env, "EXGO_ZDOTDIR="+original)
	}
	return env
}

// mark는 hooks.zsh가 보낸 표시를 처리한다.
//
//	7717;비밀값;start;명령;폴더
//	7717;비밀값;end;종료 코드
//	7717;비밀값;ready;폴더
//
// ready는 PowerShell(hooks.ps1)이 명령을 입력받기 시작할 때 보낸다. 실행 중이던 명령이 있으면 끝난 것이다.
func (r *recorder) mark(data []byte) bool {
	fields := strings.Split(string(data), ";")
	if len(fields) < 4 || fields[1] != r.secret {
		return true
	}
	switch {
	case fields[2] == "start" && len(fields) == 5:
		text, err1 := base64.StdEncoding.DecodeString(fields[3])
		directory, err2 := base64.StdEncoding.DecodeString(fields[4])
		if err1 == nil && err2 == nil {
			r.waiting = false
			r.running = &history.Command{Text: string(text), Directory: string(directory), StartedAt: time.Now()}
			r.hidden, r.kept = r.private, nil
			if r.watching {
				r.kept = new(string) // 출력은 저장하지 않는다
				if strings.HasPrefix(r.running.Text, " ") {
					r.hidden = true // 빈칸으로 시작한 명령은 기록하지 않는다. 그래도 닫기 전에 물어봐야 해서 실행 중인 것은 안다
				}
			}
			if !r.hidden {
				r.unsaved = append(r.unsaved, r.running)
			}
			r.marking = true
		}
	case fields[2] == "end" && r.running != nil && !r.closing:
		r.running.ExitCode, _ = strconv.Atoi(fields[3])
		r.running.Exited = true
		r.end()
	case fields[2] == "ready":
		if folder, err := base64.StdEncoding.DecodeString(fields[3]); err == nil {
			r.folder = string(folder)
		}
		r.waiting = true
		if r.running != nil && !r.closing {
			r.end()
		}
	}
	return true
}

// end는 실행 중인 명령에 끝난 시각과 지금까지의 출력을 적고, 저장할 목록에 넣는다.
func (r *recorder) end() {
	if !r.hidden {
		r.keep()
		r.running.EndedAt = time.Now()
		r.running.Output = *r.kept
		r.unsaved = append(r.unsaved, r.running)
	}
	r.running = nil
}

// keep은 실행 중인 명령의 출력을 지금까지 나온 것으로 정한다. 이미 정했으면 바꾸지 않는다.
// 명령의 내용은 다른 고루틴이 저장하는 중일 수 있어서 여기서 고치지 않고, 끝날 때 end가 적는다.
func (r *recorder) keep() {
	if r.running != nil && r.kept == nil {
		output := r.output()
		r.kept = &output
	}
}

// output은 명령을 입력한 줄 다음부터 커서까지, 화면 표에 남은 글자를 꺼낸다.
// 화면 표에서 꺼내므로 색 신호나 진행률처럼 덮어쓴 글자는 섞이지 않는다.
func (r *recorder) output() string {
	if r.screen.IsAltScreen() {
		return "" // vim처럼 화면 전체를 쓰는 프로그램이 켜진 채 칸이 닫혔다. 그 화면은 출력이 아니다.
	}
	start := -r.screen.ScrollbackLen() // 출력이 너무 길어 표시가 사라졌으면, 남아 있는 맨 위부터
	if marks := r.screen.Marks(cvt.OutputStart); len(marks) > 0 {
		start = marks[len(marks)-1] + 1
	}
	cursor := r.screen.CursorPosition()
	if start > cursor.Y {
		return ""
	}
	text := r.screen.Text(image.Pt(0, start), cursor)
	if !strings.HasSuffix(text, "\n") {
		// 출력이 줄바꿈 없이 끝나면 zsh가 뒤에 %를 붙여 보여 준다. 출력이 아니므로 뺀다.
		text = strings.TrimSuffix(strings.TrimRight(text, " "), "%")
	}
	return strings.TrimRight(text, " \n")
}
