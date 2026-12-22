package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	ctx := context.Background()
	// Vai chamar o cancelamento automaticamente dps do tempo passado
	ctx, cancel := context.WithTimeout(ctx, time.Second*2)
	defer cancel()

	go worker(ctx, 1)
	go worker(ctx, 2)

	time.Sleep(time.Second * 4)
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
