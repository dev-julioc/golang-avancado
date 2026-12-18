package main

import (
	"fmt"
	"sync"
	"time"
)

type BancoDeDados struct {
	conectado bool
}

var (
	bancoDeDado *BancoDeDados
	once        sync.Once
)

func ObterBancoDeDados() *BancoDeDados {
	// Só é acessado uma vez por causa do Once
	once.Do(func() {
		fmt.Println("Conectando com o banco de dados...")
		time.Sleep(time.Second * 2)
		bancoDeDado = &BancoDeDados{conectado: true}
		fmt.Println("Conectado!")
	})
	// As coutras chamadas caiem direto aqui sem passar pelo once
	return bancoDeDado
}

func main() {
	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fmt.Printf("Goroutine %d tentando acessar o banco...\n", i)
			banco := ObterBancoDeDados()
			fmt.Printf("Goroutine %d acessou o banco. Conectado = %v\n", i, banco.conectado)
		}()
	}

	wg.Wait()
	fmt.Println("Fim")
}
