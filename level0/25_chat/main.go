// 25장. 여러 명이 접속하는 채팅.
package main

import (
	"flag"
	"fmt"
	"net"
	"os"
)

func main() {
	address := flag.String("address", "127.0.0.1:7700", "서버 `주소`")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "서버 켜기: go run ./25_chat server\n들어가기:  go run ./25_chat 이름")
		os.Exit(1)
	}

	var err error
	if name := flag.Arg(0); name == "server" {
		err = startServer(*address)
	} else {
		err = join(*address, name, os.Stdin, os.Stdout)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "오류:", err)
		os.Exit(1)
	}
}

func startServer(address string) error {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	fmt.Println("채팅 서버를 켰어요. 끝내려면 Ctrl+C:", listener.Addr())
	return serve(listener)
}
