package main

import (
	"fmt"
	"time"
)

func main() {
	//goroutines

	// duas ou mais goroutines acessando o mesmo dado ao mesmo tempo
	// pelo menos um desses acessos tem que ser uma escrita.

	// Exemplo de race condition

	m := make(map[int]int)

	go func() {
		for i := 0; i <= 100; i++ {
			m[i] = i
		}
	}()

	go func() {
		for i := 0; i <= 100; i++ {
			fmt.Println(m[i])
		}
	}()

	time.Sleep(time.Second * 5)

	fmt.Println(m)
}
