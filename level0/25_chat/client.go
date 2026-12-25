package main

import (
	"fmt"
	"io"
	"net"
)

// join은 서버에 접속해서, 입력은 서버로 보내고 서버가 보낸 말은 출력한다.
func join(address, name string, in io.Reader, out io.Writer) error {
	conn, err := net.Dial("tcp", address)
	if err != nil {
		return fmt.Errorf("서버에 접속하지 못했어요. 먼저 서버를 켜 주세요: %w", err)
	}
	defer conn.Close()
	if _, err := fmt.Fprintln(conn, name); err != nil {
		return err
	}
	go func() {
		io.Copy(conn, in)
		conn.(*net.TCPConn).CloseWrite() // 입력이 끝났다(Ctrl+D)고 서버에 알린다
	}()
	_, err = io.Copy(out, conn) // 서버가 끊을 때까지
	fmt.Fprintln(out, "* 연결이 끝났어요")
	return err
}
