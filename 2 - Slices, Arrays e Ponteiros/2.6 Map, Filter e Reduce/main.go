package main

import "fmt"

type mySlice []int

func main() {
	// map -> recebe uma lista [1, 2, 3, 4] --> Aplica uma transformação em cada item da lista [2, 4, 6, 8]

	// filter -> recebe uma lista [1, 2, 3, 4] --> Aplica algum filtro e retorna a lista filtrada [2, 4]

	// Reduce -> recebe uma lista [1, 2, 3, 4] --> Retorna um valor final, por exemplo a soma de todos 10

	var lista = mySlice{1, 2, 3, 4}

	lista = lista.Filter(func(i int) bool {
		return i%2 == 0
	})

	lista = lista.Map(func(i int) int {
		return i * 10
	})

	soma := lista.Reduce(func(i1, i2 int) int {
		return i1 + i2
	}, 0)

	fmt.Println(lista)
	fmt.Println(soma)
}

func (m mySlice) Filter(condicao func(int) bool) mySlice {
	var resultado mySlice

	for _, numero := range m {
		if condicao(numero) {
			resultado = append(resultado, numero)
		}
	}
	return resultado
}

func (m mySlice) Map(trans func(int) int) mySlice {
	var resultado mySlice

	for _, numero := range m {
		resultado = append(resultado, trans(numero))
	}

	return resultado
}

func (m mySlice) Reduce(acumulador func(int, int) int, inicial int) int {
	var resultado = inicial

	for _, numero := range m {
		resultado = acumulador(resultado, numero)
	}

	return resultado
}
