package main

import (
	"context"
	"fmt"
)

type (
	MyString1 string
	MyString2 string
)

func main() {
	// O context no Go é uma ferramenta para passar informações compartilhadas e
	// controlar o ciclo de vida de operações em um programa
	ctx := context.Background()

	// Colocar valor no context, retorna um outro contexto
	ctx = context.WithValue(ctx, "chave", "valor")
	// para evitar de mais de uma pessoa mexer na mesma chave, pode usar o mesmo nome mas com tipo diferente
	ctx = context.WithValue(ctx, MyString1("chave"), "valor")
	ctx = context.WithValue(ctx, MyString2("chave"), "valor")
	leitura(ctx)
}

func leitura(ctx context.Context) {
	valorArmazenado := ctx.Value("chave")

	if valorArmazenado != nil {
		fmt.Println("Valor encontrado: ", valorArmazenado)
	} else {
		fmt.Println("Valor não encontrado.")
	}
}
