package main

import (
	"context"
	"fmt"
	"time"

	"github.com/dev-julioc/golang-avancado-ia/context/contexto-customizado/custom"
)

func main() {
	// Contexto base com timeout

	ctxPai, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Cria um contexto customizado que ignora o timeout
	customCtx := custom.NewContext(ctxPai, map[string]any{
		"chave": "valor",
	})

	// Inicia uma goroutine que verifica o comportamento do CustomContext
	go func() {
		select {
		case <-customCtx.Done():
			fmt.Println("Contexto customizado foi cancelado: ", customCtx.Err())
		case <-time.After(5 * time.Second):
			fmt.Println("5 segundos se passaram...")
		}
	}()

	time.Sleep(6 * time.Second)
	fmt.Println("Finalizado")
}
