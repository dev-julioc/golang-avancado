package main

import (
	"fmt"
	"sync"
)

func main() {

	var (
		m  = make(map[int]int)
		mu sync.Mutex
		wg sync.WaitGroup
	)

	wg.Add(100)

	for i := 1; i <= 100; i++ {
		go func() {
			defer wg.Done()
			mu.Lock()
			m[i] = i
			mu.Unlock()

		}()
	}

	wg.Wait()

	fmt.Println(m)
}
