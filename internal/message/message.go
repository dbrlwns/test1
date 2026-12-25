// Package message는 화면 담당(client)과 서버(server)가 함께 지키는 약속이다.
// 둘이 무엇을 주고받고, 어디에서 만나는지가 들어 있다.
package message

import (
	"encoding/gob"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/charmbracelet/x/ansi"
)

// InsideKey는 칸 안의 프로그램이, 자기가 이 프로그램 안에 있다는 걸 알게 해 주는 환경 변수다.
const InsideKey = "EXGO"

// SharedModes는 선택된 칸의 프로그램이 켜면 진짜 터미널에도 켜는 설정이다.
// 그래야 방향키와 붙여넣기가 그 프로그램이 기대하는 모양으로 들어온다.
var SharedModes = []ansi.Mode{ansi.ModeCursorKeys, ansi.ModeBracketedPaste}

// Request는 화면 담당이 서버에 보내는 것이다.
type Request struct {
	Keys       []byte
	Cols, Rows int // 창 크기를 알릴 때만 0이 아니다
}

// Reply는 서버가 화면 담당에 보내는 것이다.
type Reply struct {
	Draw    []byte
	Goodbye string // 비어 있지 않으면 연결을 끝낸다는 뜻이고, 사용자에게 보여 줄 말이다
}

// Link는 서버와 화면 담당을 잇는 연결이다.
type Link struct {
	net.Conn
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
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "exgo")
	return dir, os.MkdirAll(dir, 0o700)
}

// 소켓은 나만 열 수 있는 폴더(DataDir) 안에 있어서, 다른 사용자는 서버에 접속할 수 없다.
func SocketPath(dir string) string { return filepath.Join(dir, "server.sock") }
func LogPath(dir string) string    { return filepath.Join(dir, "server.log") }
