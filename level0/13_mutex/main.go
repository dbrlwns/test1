// 13장. 여러 고루틴이 같은 값을 안전하게 쓰기.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// account는 잠금과 그 잠금이 지키는 값을 나란히 둔다.
type account struct {
	mu      sync.Mutex // 아래 balance를 지킨다
	balance int
}

func (a *account) deposit(amount int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.balance += amount
}

func (a *account) total() int {
	a.mu.Lock() // 읽을 때도 잠근다
	defer a.mu.Unlock()
	return a.balance
}

// dictionary는 읽는 일이 훨씬 많을 때 쓰는 잠금을 쓴다.
type dictionary struct {
	mu    sync.RWMutex
	words map[string]string
}

func (d *dictionary) find(word string) string {
	d.mu.RLock() // 읽는 사람끼리는 함께 들어간다
	defer d.mu.RUnlock()
	return d.words[word]
}

func (d *dictionary) add(word, meaning string) {
	d.mu.Lock() // 쓰는 사람은 혼자 들어간다
	defer d.mu.Unlock()
	d.words[word] = meaning
}

func main() {
	fmt.Println("== Mutex")
	var a account
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			for range 1000 {
				a.deposit(1)
			}
		})
	}
	wg.Wait()
	fmt.Println(a.total())

	fmt.Println("== RWMutex")
	d := dictionary{words: map[string]string{}}
	d.add("shell", "명령을 받아 실행하는 프로그램")
	for range 100 {
		wg.Go(func() { d.find("shell") })
	}
	wg.Wait()
	fmt.Println(d.find("shell"))

	fmt.Println("== atomic: 숫자 하나만 셀 때")
	var visits atomic.Int64
	for range 100 {
		wg.Go(func() { visits.Add(1) })
	}
	wg.Wait()
	fmt.Println(visits.Load())

	fmt.Println("== 한 번만 준비하기")
	load := sync.OnceValue(func() string {
		fmt.Println("(설정을 읽는다)")
		return "설정값"
	})
	fmt.Println(load())
	fmt.Println(load()) // 두 번째부터는 기억해 둔 값을 준다
}
