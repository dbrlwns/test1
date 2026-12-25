// 11장. 고루틴으로 동시에 일하기.
package main

import (
	"fmt"
	"sync"
	"time"
)

// download는 0.1초 걸리는 일을 흉내 낸다.
func download(name string) string {
	time.Sleep(100 * time.Millisecond)
	return name + " 받음"
}

// took은 걸린 시간을 0.1초 단위로 보여 준다.
func took(start time.Time) time.Duration {
	return time.Since(start).Round(100 * time.Millisecond)
}

func main() {
	names := []string{"사진", "음악", "영상"}

	fmt.Println("== 차례로")
	start := time.Now()
	for _, name := range names {
		fmt.Println(download(name))
	}
	fmt.Println("약", took(start))

	fmt.Println("== 동시에")
	start = time.Now()
	results := make([]string, len(names)) // 고루틴마다 자기 자리에만 쓴다
	var wg sync.WaitGroup
	for i, name := range names {
		wg.Go(func() {
			results[i] = download(name)
		})
	}
	wg.Wait() // 모두 끝날 때까지 기다린다
	fmt.Println(results)
	fmt.Println("약", took(start))

	fmt.Println("== 고루틴 만 개")
	start = time.Now()
	for range 10_000 {
		wg.Go(func() { download("작은 파일") })
	}
	wg.Wait()
	fmt.Println("1초 안에 끝났나?", time.Since(start) < time.Second)
}
