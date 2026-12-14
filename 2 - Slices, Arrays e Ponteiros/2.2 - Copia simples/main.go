package main

import "fmt"

func main() {
	//Slice é um pedaço de um array interno, se voce modifica uma cópia, os dois vão mudar por estar apontando para o mesmo array interno
	fmt.Println("----- Cópia Insegura -----")
	slice1 := []int{1, 2, 3}
	var slice2 = slice1

	fmt.Println("slice 1: ", slice1)
	fmt.Println("slice 2: ", slice2)

	slice1[0] = 10

	fmt.Println("slice 1: ", slice1)
	fmt.Println("slice 2: ", slice2)

	slice2 = append(slice2, 6)
	slice2[0] = 99

	fmt.Println("slice 1: ", slice1)
	fmt.Println("slice 2: ", slice2)

	fmt.Println("----- Cópia Segura -----")

	var slice3 = []int{1, 2, 3}
	var slice4 = make([]int, len(slice3))
	copy(slice4, slice3)

	fmt.Println("slice 3: ", slice3)
	fmt.Println("slice 4: ", slice4)

	slice4[0] = 10

	fmt.Println("slice 3: ", slice3)
	fmt.Println("slice 4: ", slice4)

}
