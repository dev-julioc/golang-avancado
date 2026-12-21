package main

import (
	"fmt"

	"golang.org/x/exp/constraints"
)

type (
	Pessoa struct {
		Nome  string
		Idade int
	}
)

type Buscavel interface {
	constraints.Integer | string | Pessoa
}

func Busca[T Buscavel](lista []T, f func(T) bool) int {
	for i, valor := range lista {
		if f(valor) {
			return i
		}
	}

	return -1
}

func main() {
	var (
		numeros  = []int{1, 2, 3}
		palavras = []string{"Olá", "Mundo"}

		pessoas = []Pessoa{
			{
				Nome:  "Julio",
				Idade: 29,
			},
			{
				Nome:  "Sabrina",
				Idade: 27,
			},
		}
	)

	resultado := Busca(numeros, func(n int) bool {
		return n == 3
	})

	fmt.Println("Posição do número que atendeu a condição - ", resultado)

	resultado2 := Busca(palavras, func(s string) bool {
		return len(s) > 4
	})

	fmt.Println("Posição da string que atendeu a condição - ", resultado2)

	resultado3 := Busca(pessoas, func(p Pessoa) bool {
		return p.Idade > 28
	})

	fmt.Println("Possicação da pessoa que atendeu a condiação - ", resultado3)
}
