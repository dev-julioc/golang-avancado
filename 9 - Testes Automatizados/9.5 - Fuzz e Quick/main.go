package main

import (
	"fmt"

	"github.com/dev-julioc/golang-avancado-ia/teste-automatizado/fuzz-quick/utils"
)

func main() {
	invertida := utils.InverterString("Minha String")
	fmt.Println(invertida)

	slice := []int{1, 2, 3, 4, 5, 7, 10}
	fmt.Println(utils.VerificarOrdenacao(slice))
}
