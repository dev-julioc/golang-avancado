package main

import "fmt"

type Pessoa struct {
	Nome  *string
	Idade int
}

func main() {
	var nome = "Julio"
	pessoa1 := Pessoa{&nome, 20}

	pessoa2 := pessoa1

	fmt.Println(*pessoa1.Nome)
	fmt.Println(*pessoa2.Nome)

	pessoa2.Nome = toPointer("Sabrina")

	fmt.Println(*pessoa1.Nome)
	fmt.Println(*pessoa2.Nome)

	pessoa3 := Pessoa{toPointer("Henry"), 2}

	pessoa4 := deepCopy(pessoa3)

	*pessoa3.Nome = "Augusto"

	fmt.Println(*pessoa3.Nome)
	fmt.Println(*pessoa4.Nome)

	pessoaList := []Pessoa{pessoa1, pessoa2, pessoa3}

	pessoaList2 := deepCopyList(pessoaList)

	fmt.Println(pessoaList)
	fmt.Println(pessoaList2)
}

func toPointer(s string) *string {
	return &s
}

func deepCopy(p Pessoa) Pessoa {
	var destino Pessoa

	destino.Idade = p.Idade
	destino.Nome = toPointer(*p.Nome)

	return destino
}

func deepCopyList(origem []Pessoa) []Pessoa {
	var destino = make([]Pessoa, len(origem))

	for i, pessoa := range origem {
		destino[i] = deepCopy(pessoa)
	}

	return destino
}
