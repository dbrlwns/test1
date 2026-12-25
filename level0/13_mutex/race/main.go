// 일부러 틀리게 만든 예제. 잠그지 않으면 어떻게 되는지 본다.
package main

import (
	"fmt"
	"sync"
)

func main() {
	balance := 0
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			for range 1000 {
				balance++ // 여러 고루틴이 동시에 고친다
			}
		})
	}
	wg.Wait()
	fmt.Println("100000이어야 하는데:", balance)
}
