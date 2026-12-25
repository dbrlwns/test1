package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestPracticeSites(t *testing.T) {
	targets, closeAll := practiceSites()
	defer closeAll()
	want := []string{
		"빠른 사이트: 정상 (200)",
		"고장 난 사이트: 문제 있음 (500)",
		"답이 없는 사이트: 시간 초과",
		"꺼진 사이트: 접속 실패",
	}
	for i, r := range checkAll(context.Background(), targets, 2, 300*time.Millisecond) {
		if r.String() != want[i] {
			t.Errorf("%d번째 결과 %q, 기대한 값 %q", i, r, want[i])
		}
	}
}

// 일꾼 수보다 많은 요청이 한꺼번에 나가면 안 된다.
func TestWorkersLimit(t *testing.T) {
	var now, most atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := now.Add(1)
		defer now.Add(-1)
		for old := most.Load(); n > old && !most.CompareAndSwap(old, n); old = most.Load() {
		}
		time.Sleep(20 * time.Millisecond)
	}))
	defer server.Close()

	targets := make([]target, 12)
	for i := range targets {
		targets[i] = target{"사이트", server.URL}
	}
	checkAll(context.Background(), targets, 3, 5*time.Second)
	if most.Load() != 3 {
		t.Errorf("한꺼번에 나간 요청이 %d개, 기대한 값 3개", most.Load())
	}
}

func TestCancelStopsEverything(t *testing.T) {
	targets, closeAll := practiceSites()
	defer closeAll()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, r := range checkAll(ctx, targets, 2, time.Minute) {
		if r.String() != r.target.name+": 취소" {
			t.Errorf("취소했는데 %q", r)
		}
	}
}
