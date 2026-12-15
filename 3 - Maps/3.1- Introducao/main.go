package main

import "fmt"

func main() {
	//estrutura de chave e valor
	meuMap := map[string]any{
		"Idade":  1,
		"Nome":   "Julio",
		"Cidade": "Salesópolis",
	}

	fmt.Println(meuMap)

	// O Map não garante ordenação quando é interado
	for chave, valor := range meuMap {
		fmt.Println(chave, valor)
	}

	fmt.Println("---------------")

	meuMap2 := map[string]any{}

	meuMap2["chave"] = "Valor"

	fmt.Println(meuMap2)

	// Ok evita cair no panic caso o valor seja Nil
	var meuValor, ok = meuMap2["chaave"].(string)
	if ok {
		fmt.Println(meuValor)
	} else {
		fmt.Println("Valor não encontrado")
	}

}
