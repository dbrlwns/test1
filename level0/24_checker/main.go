// 24장. 여러 사이트를 동시에 점검하기.
package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/signal"
	"strings"
	"time"
)

func main() {
	workers := flag.Int("workers", 3, "동시에 확인할 `개수`")
	limit := flag.Duration("limit", time.Second, "하나에 기다릴 `시간`")
	flag.Parse()
	if *workers < 1 {
		fmt.Fprintln(os.Stderr, "오류: -workers는 1 이상이어야 해요")
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	var targets []target
	for _, url := range flag.Args() {
		if !strings.Contains(url, "://") {
			url = "https://" + url
		}
		targets = append(targets, target{name: url, url: url})
	}
	if len(targets) == 0 {
		fmt.Println("주소가 없어서 연습용 사이트를 확인해요")
		var closeAll func()
		targets, closeAll = practiceSites()
		defer closeAll()
	}

	for _, r := range checkAll(ctx, targets, *workers, *limit) {
		fmt.Println(r)
	}
}

// practiceSites는 인터넷 없이 연습할 수 있게 이 프로그램 안에 작은 서버들을 띄운다.
func practiceSites() ([]target, func()) {
	fast := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "안녕")
	}))
	broken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "고장", http.StatusInternalServerError)
	}))
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(time.Minute):
		case <-r.Context().Done(): // 상대가 포기하면 같이 그만둔다
		}
	}))
	gone := httptest.NewServer(http.NotFoundHandler())
	gone.Close() // 꺼진 사이트

	targets := []target{
		{"빠른 사이트", fast.URL},
		{"고장 난 사이트", broken.URL},
		{"답이 없는 사이트", slow.URL},
		{"꺼진 사이트", gone.URL},
	}
	return targets, func() {
		fast.Close()
		broken.Close()
		slow.Close()
	}
}
