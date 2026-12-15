package main

import (
	"fmt"
	"sync"
)

func main() {

	var (
		m  sync.Map
		wg sync.WaitGroup
	)

	wg.Add(100)

	for i := 1; i <= 100; i++ {
		go func() {
			defer wg.Done()
			m.Store(i, i)
		}()
	}

	wg.Wait()

	m.Range(func(key, value any) bool {
		fmt.Println(key, value)
		return true
	})

	valor, ok := m.Load(50)

	if ok {
		fmt.Println(valor)
	} else {
		fmt.Println("Valor não encontrado")
	}
}
