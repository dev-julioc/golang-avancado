package main

import "fmt"

type MyInt int

// Constrant
type Number interface {
	// O ~ significa que ele pega o int e tudo que for baseado em int como o MyInt
	~int | float64
}

func Soma[T Number](a, b T) T {
	return a + b
}

func main() {
	var (
		x1 = int(100)
		x2 = int(200)

		y1 = float64(100.5)
		y2 = float64(200.5)

		z1 = MyInt(50)
		z2 = MyInt(60)
	)

	fmt.Println("Soma de x1 + x2: ", Soma(x1, x2))
	fmt.Println("Soma de y1 + y2: ", Soma(y1, y2))

	//fmt.Println("Soma de x1 + y1: ", Soma(x1, y1))

	//fmt.Println("Soma de x1 + x2 como int64: ", Soma(int64(x1), int64(x2)))
	fmt.Println("Soma de z1 + z2: ", Soma(z1, z2))
}
