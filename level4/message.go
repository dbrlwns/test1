package main

import (
	"encoding/gob"
	"net"
	"path/filepath"
	"sync"
	"time"
)

// request는 화면 담당이 서버에 보내는 것이다.
type request struct {
	Keys       []byte
	Cols, Rows int // 창 크기를 알릴 때만 0이 아니다
}

// reply는 서버가 화면 담당에 보내는 것이다.
type reply struct {
	Draw    []byte
	Goodbye string // 비어 있지 않으면 연결을 끝낸다는 뜻이고, 사용자에게 보여 줄 말이다
}

// link는 서버와 화면 담당을 잇는 연결이다.
type link struct {
	net.Conn
	decoder *gob.Decoder
	mu      sync.Mutex // 메시지 두 개가 섞여 나가지 않게 한다
	encoder *gob.Encoder
}

func newLink(conn net.Conn) *link {
	return &link{Conn: conn, decoder: gob.NewDecoder(conn), encoder: gob.NewEncoder(conn)}
}

func (l *link) send(message any, timeout time.Duration) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if timeout > 0 {
		l.SetWriteDeadline(time.Now().Add(timeout))
	}
	return l.encoder.Encode(message)
}

// 소켓은 나만 열 수 있는 폴더(dataDir) 안에 있어서, 다른 사용자는 서버에 접속할 수 없다.
func socketPath(dir string) string { return filepath.Join(dir, "server.sock") }
func logPath(dir string) string    { return filepath.Join(dir, "server.log") }
