// 21장. 웹 서버와 클라이언트.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"time"
)

type note struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

// board는 메모를 메모리에 갖고 있다. 요청마다 고루틴이 다르므로 잠금이 필요하다.
type board struct {
	mu    sync.Mutex
	notes []note
}

func (b *board) add(text string) note {
	b.mu.Lock()
	defer b.mu.Unlock()
	n := note{ID: len(b.notes) + 1, Text: text}
	b.notes = append(b.notes, n)
	return n
}

func (b *board) all() []note {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]note{}, b.notes...) // 복사본을 준다
}

// ---- 서버 ----

func newHandler(b *board) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello/{name}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "안녕하세요, %s님\n", r.PathValue("name"))
	})
	mux.HandleFunc("GET /notes", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, b.all())
	})
	mux.HandleFunc("POST /notes", func(w http.ResponseWriter, r *http.Request) {
		var input note
		body := http.MaxBytesReader(w, r.Body, 1<<20) // 1MB까지만 받는다
		if err := json.NewDecoder(body).Decode(&input); err != nil || input.Text == "" {
			http.Error(w, "text를 적어 주세요", http.StatusBadRequest)
			return // 빼먹으면 아래까지 실행된다
		}
		writeJSON(w, http.StatusCreated, b.add(input.Text))
	})
	return mux
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

// serve는 ctx가 취소될 때까지 요청을 받고, 처리 중인 요청을 마친 뒤 끝난다.
func serve(ctx context.Context, listener net.Listener) error {
	server := &http.Server{Handler: newHandler(&board{}), ReadHeaderTimeout: 5 * time.Second}
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	limit, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return server.Shutdown(limit)
}

// ---- 클라이언트 ----

// http.DefaultClient에는 시간제한이 없으므로 직접 만든다.
var client = &http.Client{Timeout: 5 * time.Second}

func call(ctx context.Context, method, url string, body []byte) error {
	request, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	text, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}
	fmt.Printf("%s %s → %d %s\n", method, request.URL.Path, response.StatusCode, bytes.TrimSpace(text))
	return nil
}

func demo(ctx context.Context, base string) error {
	return errors.Join(
		call(ctx, "GET", base+"/hello/민수", nil),
		call(ctx, "POST", base+"/notes", []byte(`{"text": "우유 사기"}`)),
		call(ctx, "POST", base+"/notes", []byte(`{}`)),
		call(ctx, "GET", base+"/notes", nil),
		call(ctx, "GET", base+"/없는주소", nil),
	)
}

func main() {
	stay := flag.Bool("serve", false, "브라우저로 볼 수 있게 계속 켜 둔다")
	flag.Parse()
	if err := run(*stay); err != nil {
		fmt.Fprintln(os.Stderr, "오류:", err)
		os.Exit(1)
	}
}

func run(stay bool) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	address := "127.0.0.1:0" // 0은 비어 있는 번호를 알아서 고르라는 뜻이다
	if stay {
		address = "127.0.0.1:8080"
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	if stay {
		fmt.Println("http://127.0.0.1:8080/hello/민수 를 열어 보세요. 끝내려면 Ctrl+C")
		return serve(ctx, listener)
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	finished := make(chan error, 1)
	go func() { finished <- serve(ctx, listener) }()
	err = demo(ctx, "http://"+listener.Addr().String())
	cancel() // 서버를 끈다
	return errors.Join(err, <-finished)
}
