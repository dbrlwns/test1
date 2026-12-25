package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type target struct{ name, url string }

type result struct {
	target target
	status int
	err    error
}

func (r result) String() string {
	switch {
	case errors.Is(r.err, context.DeadlineExceeded):
		return r.target.name + ": 시간 초과"
	case errors.Is(r.err, context.Canceled):
		return r.target.name + ": 취소"
	case r.err != nil:
		return r.target.name + ": 접속 실패"
	case r.status >= 400:
		return fmt.Sprintf("%s: 문제 있음 (%d)", r.target.name, r.status)
	}
	return fmt.Sprintf("%s: 정상 (%d)", r.target.name, r.status)
}

func check(ctx context.Context, t target, limit time.Duration) result {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, t.url, nil)
	if err != nil {
		return result{target: t, err: err}
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return result{target: t, err: err}
	}
	response.Body.Close()
	return result{target: t, status: response.StatusCode}
}

// checkAll은 일꾼 여러 명이 나눠서 확인하고, 결과는 받은 순서 그대로 돌려준다.
func checkAll(ctx context.Context, targets []target, workers int, limit time.Duration) []result {
	results := make([]result, len(targets))
	jobs := make(chan int) // 몇 번째 것을 할지
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for i := range jobs {
				results[i] = check(ctx, targets[i], limit)
			}
		})
	}
	for i := range targets {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return results
}
