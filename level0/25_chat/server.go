package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"unicode"
)

// 한 사람에게 이만큼 밀리면 연결을 끊는다. 느린 한 명 때문에 모두가 멈추면 안 된다.
const outboxSize = 16

type member struct {
	name string
	conn net.Conn
	out  chan string // 이 사람에게 보낼 말
}

type message struct {
	from *member
	text string
}

// room의 채널로 들어온 소식은 run 하나가 차례로 처리한다.
type room struct {
	joined chan *member
	left   chan *member
	said   chan message
}

func serve(listener net.Listener) error {
	r := room{joined: make(chan *member), left: make(chan *member), said: make(chan message)}
	go r.run()
	for {
		conn, err := listener.Accept()
		if err != nil {
			return err
		}
		go r.listen(conn)
	}
}

// run은 누가 있는지 아는 유일한 고루틴이다. 그래서 members에 잠금이 필요 없다.
func (r room) run() {
	members := map[*member]bool{}
	tell := func(text string, except *member) {
		for m := range members {
			if m == except {
				continue
			}
			select {
			case m.out <- text:
			default: // 너무 밀렸다. 연결을 끊으면 listen이 끝나면서 left로 알려 온다
				m.conn.Close()
			}
		}
	}

	for {
		select {
		case m := <-r.joined:
			members[m] = true
			m.out <- fmt.Sprintf("* 어서 오세요, %s님. 지금 %d명이 있어요", m.name, len(members))
			tell("* "+m.name+"님이 들어왔어요", m)
		case m := <-r.left:
			delete(members, m)
			close(m.out)
			tell("* "+m.name+"님이 나갔어요", nil)
		case msg := <-r.said:
			tell(msg.from.name+": "+msg.text, msg.from)
		}
	}
}

// listen은 한 사람이 보내는 줄을 받는다. 첫 줄은 이름이다.
func (r room) listen(conn net.Conn) {
	defer conn.Close()
	lines := bufio.NewScanner(conn)
	if !lines.Scan() {
		return
	}
	m := &member{name: clean(lines.Text()), conn: conn, out: make(chan string, outboxSize)}
	if m.name == "" {
		m.name = "이름 없음"
	}
	go m.write()
	r.joined <- m
	for lines.Scan() {
		if text := clean(lines.Text()); text != "" {
			r.said <- message{m, text}
		}
	}
	r.left <- m
}

// write는 out이 닫힐 때까지 이 사람에게 말을 전한다.
func (m *member) write() {
	for text := range m.out {
		fmt.Fprintln(m.conn, text)
	}
}

// clean은 받는 사람의 터미널을 어지럽힐 수 있는 제어 문자를 뺀다.
func clean(text string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, text))
}
