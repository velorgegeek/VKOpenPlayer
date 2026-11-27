package main

import (
	"fmt"
	"sync"
)

func PrintNum(i int) {
	fmt.Println(i * 5)
}
func main() {
	wg := sync.WaitGroup{}
	order := make(chan struct{}, 3)
	for i := 1; i <= 10; i++ {
		order <- struct{}{}
		wg.Add(1)

		go func(i int) {
			defer wg.Done()
			defer func() { <-order }()
			PrintNum(i)
		}(i)
	}

	wg.Wait()
}
