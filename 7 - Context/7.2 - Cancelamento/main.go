package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)

	go worker(ctx, 1)
	go worker(ctx, 2)

	time.Sleep(time.Second * 2)
	fmt.Println("Chamando a funcao cancel")
	cancel()
	time.Sleep(time.Second * 1)

}

func worker(ctx context.Context, id int) {
	for {
		select {
		case <-ctx.Done():
			fmt.Printf("Worker %d encerrando...\n", id)
			return
		default:
			fmt.Printf("Worker %d trabalhando...\n", id)
			time.Sleep(time.Millisecond * 500)
		}
	}
}
