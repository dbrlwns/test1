// 14장. context로 취소와 시간제한 전하기.
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

const moment = 50 * time.Millisecond

// download는 다 받거나, 그만하라는 연락이 오면 끝난다.
func download(ctx context.Context, name string, need time.Duration) error {
	select {
	case <-time.After(need):
		fmt.Println(name, "받음")
		return nil
	case <-ctx.Done():
		return fmt.Errorf("%s 중단: %w", name, ctx.Err())
	}
}

func withTimeout() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*moment)
	defer cancel()
	if err := download(ctx, "작은 파일", moment); err != nil {
		fmt.Println(err)
	}
	err := download(ctx, "큰 파일", 20*moment)
	fmt.Println(err)
	fmt.Println("시간 초과인가?", errors.Is(err, context.DeadlineExceeded))
}

func withCancel() {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(moment)
		cancel() // 사용자가 취소 버튼을 눌렀다고 치자
	}()
	err := download(ctx, "영상", 20*moment)
	fmt.Println(err)
	fmt.Println("취소인가?", errors.Is(err, context.Canceled))
}

func parentAndChildren() {
	parent, cancel := context.WithCancel(context.Background())
	errs := make([]error, 3)
	var wg sync.WaitGroup
	for i := range errs {
		child, cancelChild := context.WithTimeout(parent, 20*moment)
		wg.Go(func() {
			defer cancelChild()
			errs[i] = download(child, fmt.Sprintf("조각 %d", i+1), 10*moment)
		})
	}
	cancel() // 부모 하나만 취소한다
	wg.Wait()
	for _, err := range errs {
		fmt.Println(err)
	}
}

func countUntilStopped() {
	ctx, cancel := context.WithTimeout(context.Background(), moment)
	defer cancel()
	n := 0
	for ctx.Err() == nil { // 긴 계산은 중간중간 확인한다
		n++
	}
	fmt.Println("셀 만큼 셌나?", n > 1000)
}

func main() {
	fmt.Println("== 시간제한")
	withTimeout()
	fmt.Println("== 직접 취소")
	withCancel()
	fmt.Println("== 부모를 취소하면 자식도")
	parentAndChildren()
	fmt.Println("== 반복문 멈추기")
	countUntilStopped()
}
