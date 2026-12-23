// Encadeamento - Hierarquia de contexto
package main

import (
	"context"
	"fmt"
	"time"
)

type myString string

const (
	timestamp myString = "timestamp"
	id        myString = "id"
)

func escreverCtx(identificador string, ctx context.Context) {
	fmt.Printf("[%-6s] timestamp=%v, id=%v\n", identificador, ctx.Value(timestamp), ctx.Value(id))
}

func main() {
	// Os valores do pai vai ser passado para os filhos
	// Quando cancela o contexto pai, os filhos também são cancelados

	ctxPai, cancelPai := context.WithCancel(context.WithValue(context.Background(), timestamp, time.Now().Format(time.RFC3339)))

	ctxFilho1, cancelFilho1 := context.WithCancel(context.WithValue(ctxPai, id, "contexto-filho-1"))

	ctxFilho2, cancelPai2 := context.WithCancel(context.WithValue(ctxPai, id, "contexto-filho-2"))

	fmt.Println("=== Valores dentro dos contextos ===")

	escreverCtx("pai", ctxPai)
	escreverCtx("filho1", ctxFilho1)
	escreverCtx("filho2", ctxFilho2)

	go func() {
		<-ctxPai.Done()
		fmt.Println("Contexto pai cancelado: ", ctxPai.Err())
	}()

	go func() {
		<-ctxFilho1.Done()
		fmt.Println("Contexto filho 1 cancelado: ", ctxFilho1.Err())
	}()

	go func() {
		<-ctxFilho2.Done()
		fmt.Println("Contexto filho 2 cancelado: ", ctxFilho2.Err())
	}()

	time.Sleep(time.Second * 2)
	fmt.Println("Cancelando o contexto filho 1...")
	cancelFilho1()

	time.Sleep(time.Second * 2)
	fmt.Println("Cancelando o contexto filho 1...")
	cancelPai2()

	time.Sleep(time.Second * 2)
	fmt.Println("Cancelando o contexto pai...")
	cancelPai()

	time.Sleep(time.Second * 2)
}
