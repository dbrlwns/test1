// Package message는 화면 담당(client)과 서버(server)가 함께 지키는 약속이다.
// 둘이 무엇을 주고받고, 어디에서 만나는지가 들어 있다.
package message

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/charmbracelet/x/ansi"
)

// InsideKey는 칸 안의 프로그램이, 자기가 이 프로그램 안에 있다는 걸 알게 해 주는 환경 변수다.
const InsideKey = "TTYL"

// PaneKey는 칸 안의 프로그램이, 자기가 어느 칸에 있는지 알게 해 주는 환경 변수다. 값은 칸마다 다르다.
const PaneKey = "TTYL_PANE"

// LoginKey는 셸을 로그인 셸로 띄우라는 환경 변수다. Finder에서 켠 앱은 터미널에서 켰을 때와 달리 PATH가 거의 비어
// 있어서, 셸이 사용자의 로그인 설정(.zprofile)부터 읽어야 한다.
const LoginKey = "TTYL_LOGIN"

// SharedModes는 선택된 칸의 프로그램이 켜면 진짜 터미널에도 켜는 설정이다.
// 그래야 방향키와 붙여넣기가 그 프로그램이 기대하는 모양으로 들어온다.
var SharedModes = []ansi.Mode{ansi.ModeCursorKeys, ansi.ModeBracketedPaste}

// MouseModes는 진짜 터미널이 마우스를 이 프로그램에 넘기게 하는 설정이다. 누르기, 끌기, 휠이 온다.
var MouseModes = []ansi.Mode{ansi.ModeMouseButtonEvent, ansi.ModeMouseExtSgr}

// Request는 화면 담당이나 데스크톱 앱, Claude의 훅이 서버에 보내는 것이다.
type Request struct {
	Keys       []byte
	Cols, Rows int     // 창 크기를 알릴 때만 0이 아니다
	Claude     *Claude // 훅만 채운다
	Action     *Action // 데스크톱 앱만 채운다
}

// Event는 칸에서 켠 Claude에게 생긴 일이다.
type Event int

const (
	Asked    Event = iota // 질문을 받았다. Text가 질문이다.
	Answered              // 답변이 끝났다. Text가 답변이다.
	Waiting               // 허락이나 고른 답을 기다린다
	Failed                // 오류가 나서 답변을 멈췄다
	Resumed               // 지난 대화를 이어서 켰다
	Stopped               // 사용자가 답변을 중단했다
	Closed                // Claude가 꺼졌다
)

// Claude는 칸에서 켠 Claude가 보내는 소식이다.
type Claude struct {
	Pane         string // PaneKey의 값
	Event        Event
	Conversation string // Claude가 정한 대화 번호
	Prompt       string // Claude가 정한 질문 번호
	Directory    string
	Text         string
	Tool         string // 허락을 기다리는 도구의 이름. Waiting일 때만 있다
}

// Reply는 서버가 보내는 것이다. 훅에는 저장을 마쳤다는 뜻으로 빈 Reply를 보낸다.
type Reply struct {
	Draw    []byte
	Goodbye string  // 비어 있지 않으면 연결을 끝낸다는 뜻이고, 사용자에게 보여 줄 말이다
	Done    bool    // 모든 셸이 끝나서 연결을 끝낸다
	Update  *Update // 데스크톱 앱에만 보낸다
}

// Link는 서버와 화면 담당을 잇는 연결이다.
type Link struct {
	net.Conn
	Desktop bool // 데스크톱 앱의 연결이다. 서버가 채운다
	decoder *gob.Decoder
	mu      sync.Mutex // 메시지 두 개가 섞여 나가지 않게 한다
	encoder *gob.Encoder
}

func NewLink(conn net.Conn) *Link {
	return &Link{Conn: conn, decoder: gob.NewDecoder(conn), encoder: gob.NewEncoder(conn)}
}

// Send는 메시지 하나를 보낸다. timeout 안에 보내지 못하면 오류를 돌려준다. 0이면 시간을 재지 않는다.
func (l *Link) Send(message any, timeout time.Duration) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if timeout > 0 {
		l.SetWriteDeadline(time.Now().Add(timeout))
	}
	return l.encoder.Encode(message)
}

// Receive는 메시지 하나가 올 때까지 기다렸다가 message에 담는다.
func (l *Link) Receive(message any) error {
	return l.decoder.Decode(message)
}

// DataDir은 접속 통로와 명령 기록을 두는 폴더다. 명령과 출력에는 남이 보면 안 되는 내용이
// 섞일 수 있어서 나만 열 수 있게 만든다.
func DataDir() (string, error) {
	base, err := os.UserConfigDir()
	if runtime.GOOS == "windows" { // 위의 것은 회사 컴퓨터끼리 옮겨 다니는 폴더(Roaming)라, 이 컴퓨터에만 두는 곳을 쓴다
		base, err = os.UserCacheDir()
	}
	if err != nil {
		return "", err
	}
	dir, old := filepath.Join(base, "ttyl"), filepath.Join(base, "exgo")
	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		// 옛 서버가 돌고 있으면 폴더를 옮기지 않고 그 서버에 접속한다. 칸을 모두 닫으면 다음에 켤 때 옮긴다.
		if conn, err := net.Dial("unix", SocketPath(old)); err == nil {
			conn.Close()
			return old, nil
		}
		if err := Inherit(old, dir); err != nil { // 그냥 새로 시작하면 옛 기록을 다시는 찾지 않는다
			return "", fmt.Errorf("기록 폴더의 이름을 바꾸지 못했어요. 잠시 뒤에 다시 켜 주세요: %w", err)
		}
	}
	return dir, os.MkdirAll(dir, 0o700)
}

// Inherit은 이 프로그램의 이름이 exGo였을 때 쓰던 폴더 old를 now로 옮긴다. now가 이미 있거나 old가 없으면 아무것도 하지 않는다.
func Inherit(old, now string) error {
	if _, err := os.Stat(now); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.Rename(old, now); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// 소켓은 나만 열 수 있는 폴더(DataDir) 안에 있어서, 다른 사용자는 서버에 접속할 수 없다.
func SocketPath(dir string) string { return filepath.Join(dir, "server.sock") }
func LogPath(dir string) string    { return filepath.Join(dir, "server.log") }
