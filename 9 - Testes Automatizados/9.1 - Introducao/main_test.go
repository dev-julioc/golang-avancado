package main

import (
	"reflect"
	"testing"
)

func TestContarPalavras(t *testing.T) {
	input := "Olá mundo olá go go go"

	outputEsperado := map[string]int{"olá": 2, "mundo": 1, "go": 3}
	output := ContarPalavras(input)

	if !reflect.DeepEqual(output, outputEsperado) {
		// Esse bloco abaixo é que faz o teste quebrar, sem ele, mesmo que não esteja correto, o teste não vai quebrar
		t.Errorf("ContarPalavras(%v) = %v; esperado %v", input, output, outputEsperado)
	}
}
