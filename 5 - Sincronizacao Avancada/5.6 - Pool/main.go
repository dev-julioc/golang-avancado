// Repositório temporário, armazenar vários objetos que podem ser reutilizados
// Evita ficar alocando objetos desnecessários
package main

import (
	"bytes"
	"fmt"
	"sync"
)

// O buffer é criado a primeira vez pq não tinha nenhum
// Dps de usado e resetado o buffer é devolvido no pool
// Assim a segunda chamada não precisa criar um novo, ele usa o mesmo
func main() {
	buffer := pool.Get().(*bytes.Buffer)
	buffer.WriteString("Escrevendo no buffer...")
	fmt.Println(buffer.String())

	// Limpar para que a segunda chamada não pegue as informações antigas
	buffer.Reset()
	pool.Put(buffer)

	buffer2 := pool.Get().(*bytes.Buffer)
	buffer2.WriteString("Escrevendo no buffer2...")
	fmt.Println(buffer2.String())
}

var pool = sync.Pool{
	New: func() any {
		fmt.Println("Criando novo buffer")
		return new(bytes.Buffer)
	},
}
