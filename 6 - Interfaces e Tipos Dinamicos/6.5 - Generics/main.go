package main

import "fmt"

func SomaNumerosInteiros(numeros []int) int {
	soma := 0
	for _, numero := range numeros {
		soma += numero
	}

	return soma
}

func SomaNumerosFloat(numeros []float64) float64 {
	var soma float64 = 0
	for _, numero := range numeros {
		soma += numero
	}

	return soma
}

func SomaGenerics[T int | float64](numeros []T) T {
	var soma T = 0

	for _, numero := range numeros {
		soma += numero
	}

	return soma
}

func main() {
	var (
		numerosInteiros = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
		numerosFloat    = []float64{1.0, 2.0, 3.0}
	)
	fmt.Println("---- Sem Generics ----")
	fmt.Println(SomaNumerosInteiros(numerosInteiros))
	fmt.Println(SomaNumerosFloat(numerosFloat))

	fmt.Println("---- Com Generics ----")
	fmt.Println(SomaGenerics(numerosInteiros))
	fmt.Println(SomaGenerics(numerosFloat))
}
