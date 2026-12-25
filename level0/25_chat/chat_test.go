package main

import (
	"bufio"
	"fmt"
	"net"
	"testing"
	"time"
)

// person은 테스트에서 채팅에 들어간 한 사람이다.
type person struct {
	t     *testing.T
	conn  net.Conn
	lines *bufio.Scanner
}

func enter(t *testing.T, address, name string) *person {
	t.Helper()
	conn, err := net.Dial("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	conn.SetDeadline(time.Now().Add(5 * time.Second)) // 답이 없으면 테스트가 멈추지 않고 실패한다
	p := &person{t, conn, bufio.NewScanner(conn)}
	p.say(name)
	return p
}

func (p *person) say(text string) { fmt.Fprintln(p.conn, text) }

func (p *person) hears(want string) {
	p.t.Helper()
	if !p.lines.Scan() {
		p.t.Fatalf("%q를 들어야 하는데 연결이 끝났다: %v", want, p.lines.Err())
	}
	if got := p.lines.Text(); got != want {
		p.t.Fatalf("들은 말 %q, 기대한 말 %q", got, want)
	}
}

func startTestServer(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	go serve(listener)
	return listener.Addr().String()
}

func TestTalk(t *testing.T) {
	address := startTestServer(t)
	minsu := enter(t, address, "민수")
	minsu.hears("* 어서 오세요, 민수님. 지금 1명이 있어요")
	jiyoung := enter(t, address, "지영")
	jiyoung.hears("* 어서 오세요, 지영님. 지금 2명이 있어요")
	minsu.hears("* 지영님이 들어왔어요")

	minsu.say("안녕!")
	jiyoung.hears("민수: 안녕!")
	jiyoung.say("반가워\x1b[2J") // 화면을 지우는 신호를 섞어 보낸다
	minsu.hears("지영: 반가워[2J")

	jiyoung.conn.Close()
	minsu.hears("* 지영님이 나갔어요")
}

// 받지 않는 사람이 있어도 다른 사람끼리는 계속 이야기할 수 있어야 한다.
func TestSlowMemberDoesNotBlockOthers(t *testing.T) {
	address := startTestServer(t)
	minsu := enter(t, address, "민수")
	minsu.hears("* 어서 오세요, 민수님. 지금 1명이 있어요")
	enter(t, address, "잠든 사람") // 들어와서 아무것도 읽지 않는다
	minsu.hears("* 잠든 사람님이 들어왔어요")

	long := make([]byte, 60_000)
	for i := range long {
		long[i] = 'a'
	}
	for range 300 {
		minsu.say(string(long))
	}
	minsu.hears("* 잠든 사람님이 나갔어요")
}
