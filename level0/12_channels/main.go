// 12장. 채널로 주고받고, select로 기다리기.
package main

import (
	"fmt"
	"sync"
	"time"
)

const moment = 50 * time.Millisecond

func handOver() {
	dish := make(chan string)
	go func() {
		time.Sleep(moment)
		fmt.Println("요리사: 다 됐어요")
		dish <- "볶음밥" // 받는 사람이 올 때까지 기다린다
	}()
	fmt.Println("손님: 기다리는 중")
	food := <-dish // 줄 때까지 기다린다
	fmt.Println("손님:", food, "받음")
}

func buffered() {
	box := make(chan string, 2) // 두 개까지 맡아 두는 보관함
	box <- "택배 1"
	box <- "택배 2" // 받는 사람이 없어도 자리가 있어서 안 기다린다
	fmt.Println(len(box), "개 보관 중, 최대", cap(box))
	fmt.Println(<-box, <-box)
}

// count는 보내기만 하는 채널을 받는다. 다 보내면 닫아서 끝을 알린다.
func count(out chan<- int) {
	for i := range 3 {
		out <- i
	}
	close(out)
}

func closing() {
	numbers := make(chan int)
	go count(numbers)
	for n := range numbers { // 닫힐 때까지 받는다
		fmt.Print(n, " ")
	}
	n, ok := <-numbers // 닫힌 채널은 기본값과 false를 준다
	fmt.Println("| 닫힌 뒤:", n, ok)
}

func after(wait time.Duration, text string) <-chan string {
	ch := make(chan string, 1)
	go func() {
		time.Sleep(wait)
		ch <- text
	}()
	return ch
}

func race() {
	select { // 먼저 온 것 하나만 처리한다
	case text := <-after(moment, "토끼"):
		fmt.Println("먼저 온 것:", text)
	case text := <-after(5*moment, "거북이"):
		fmt.Println("먼저 온 것:", text)
	}
}

func timeout() {
	select {
	case text := <-after(5*moment, "늦은 답"):
		fmt.Println(text)
	case <-time.After(moment):
		fmt.Println("시간 초과")
	}
}

func dontWait() {
	changed := make(chan struct{}, 1)
	for i := range 3 {
		select {
		case changed <- struct{}{}:
			fmt.Println(i, "신호를 보냈다")
		default: // 보낼 수 없으면 기다리지 않고 여기로 온다
			fmt.Println(i, "이미 신호가 있어서 넘어간다")
		}
	}
}

func stopAll() {
	stop := make(chan struct{})
	stopped := make([]bool, 3)
	var wg sync.WaitGroup
	for i := range stopped {
		wg.Go(func() {
			<-stop // 닫힐 때까지 기다린다
			stopped[i] = true
		})
	}
	close(stop) // 닫으면 기다리던 모두가 한꺼번에 깨어난다
	wg.Wait()
	fmt.Println(stopped)
}

// workers는 일꾼 세 명이 일감을 나눠 처리하게 한다.
func workers() {
	jobs := make(chan int)
	results := make(chan int)

	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			for n := range jobs { // 비는 사람이 다음 일감을 가져간다
				results <- n * n
			}
		})
	}
	go func() {
		for n := range 10 {
			jobs <- n
		}
		close(jobs) // 일감이 더 없다
		wg.Wait()
		close(results) // 결과도 더 없다
	}()

	total := 0
	for n := range results {
		total += n
	}
	fmt.Println("0부터 9까지 제곱의 합:", total)
}

func main() {
	fmt.Println("== 직접 건네주기")
	handOver()
	fmt.Println("== 보관함이 있는 채널")
	buffered()
	fmt.Println("== 닫기")
	closing()
	fmt.Println("== select: 먼저 온 것")
	race()
	fmt.Println("== select: 시간제한")
	timeout()
	fmt.Println("== select: 기다리지 않기")
	dontWait()
	fmt.Println("== 모두에게 멈추라고 알리기")
	stopAll()
	fmt.Println("== 일꾼 나누기")
	workers()
}
