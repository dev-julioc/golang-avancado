package main

import (
	"fmt"
	"time"
)

func enviar(ch chan<- int) { // chan<- canal que apenas envia
	fmt.Println("Enviando valor para o channel")
	ch <- 100
	fmt.Println("Valor enviado com sucesso")
}

func receber(ch <-chan int) { // <-chan canal que apenas recebe
	time.Sleep(time.Second)
	valor := <-ch
	fmt.Println("Valor recebido: ", valor)
}

func main() {
	// Usar channels quando precisa de - Comunicação entre goroutines
	ch := make(chan int, 3) // Channel kcom buffer -> Com o buffer, ele coloca as mensagens na fila do channel e não bloqueia a thread

	for i := 0; i < 3; i++ {
		go enviar(ch)
	}

	time.Sleep(time.Second)

	for i := 0; i < 3; i++ {
		go receber(ch)
	}

	time.Sleep(time.Second * 5)

}
