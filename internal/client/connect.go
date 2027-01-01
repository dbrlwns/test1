// Package client는 화면 담당이다. 서버를 찾아 접속하고, 없으면 띄운다.
// 터미널 판에서는 내 터미널 창에서 돌면서 키 입력을 서버에 보내고, 서버가 보낸 그림을 보여 준다.
package client

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"ttyl/internal/message"
)

// Connect는 서버에 접속한다. 돌고 있는 서버가 없으면 새로 띄운다.
func Connect(dir string, cols, rows int) (net.Conn, error) {
	if conn, err := net.Dial("unix", message.SocketPath(dir)); err == nil {
		return conn, nil
	}
	exited, err := startServer(dir, cols, rows)
	if err != nil {
		return nil, err
	}
	for range 200 {
		time.Sleep(50 * time.Millisecond)
		if conn, err := net.Dial("unix", message.SocketPath(dir)); err == nil {
			return conn, nil
		}
		select {
		case err := <-exited:
			if err != nil {
				reason, _ := os.ReadFile(message.LogPath(dir))
				return nil, fmt.Errorf("서버를 띄우지 못했어요: %s", strings.TrimSpace(string(reason)))
			}
			// 다른 창이 동시에 띄운 서버가 있어서 물러난 것이다. 그 서버를 계속 기다린다.
		default:
		}
	}
	return nil, fmt.Errorf("서버가 응답하지 않아요 (자세한 내용: %s)", message.LogPath(dir))
}

// startServer는 이 프로그램을 서버로 한 번 더 실행한다. 서버가 끝나면 exited로 알려 준다.
func startServer(dir string, cols, rows int) (exited <-chan error, err error) {
	program, err := os.Executable()
	if err != nil {
		return nil, err
	}
	log, err := os.OpenFile(message.LogPath(dir), os.O_CREATE|os.O_WRONLY|os.O_APPEND|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, err
	}
	defer log.Close()

	// 뒤에 붙인 세 낱말은 main.go가 보고 서버로 돌게 한다.
	server := exec.Command(program, "server", strconv.Itoa(cols), strconv.Itoa(rows))
	server.Stdout, server.Stderr = log, log
	// 이 터미널 창과의 연결을 끊는다. 그래야 창을 닫아도 서버가 같이 꺼지지 않는다.
	server.SysProcAttr = detached
	if err := server.Start(); err != nil {
		return nil, err
	}
	done := make(chan error, 1)
	go func() { done <- server.Wait() }()
	return done, nil
}
