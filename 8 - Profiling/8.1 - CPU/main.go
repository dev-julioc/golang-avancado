// Processo que faz dentro do código para verificar de forma aprofundada a execução do código
// Boa para analisar algum problema no código
// Analisar perda de perfomace, consumo de memória etc

package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"runtime/pprof"
	"time"
)

// Profile - Criação de perfis
// Verificar o consumo de CPU - Criar um profile de CPU
// Verificar goroutines - Criar um profile de goroutines
func main() {
	// Criação do arquivo de perfil (profile) de CPU
	f, err := os.Create("cpu.prof")
	if err != nil {
		fmt.Println("Erro ao criar o arquivo de perfil: ", err)
		return
	}
	defer f.Close()

	//Inicio do profiling de CPU
	if err := pprof.StartCPUProfile(f); err != nil {
		fmt.Println("Erro ao iniciar perfil de CPU: ", err)
	}
	defer pprof.StopCPUProfile()

	// Executa uma carga de trabalho complexa
	trabalhoComplexo()

	fmt.Println("Perfil de CPU salvo em -complex_cpu.prof-")
}

func trabalhoComplexo() {
	resultados := make(chan int, 5)

	// Executa operações concorrentes
	for i := 0; i < 5; i++ {
		go func() {
			resultados <- somaPesada()
		}()
	}

	// Aguarda os resultados
	for i := 0; i < 5; i++ {
		go func() {
			resultado := <-resultados
			fmt.Printf("Resultado %d: %d\n", i+1, resultado)
		}()
	}

	// Realiza operações sequenciais
	for i := 0; i < 3; i++ {
		calculoPesado()
		fmt.Printf("Calculo pesado realizdo. Iteração: %d\n", i)
	}
}

func somaPesada() int {
	total := 0
	for i := 0; i < 1_000_000; i++ {
		// Gera um numero aleatorio entre 0 a 100
		total += rand.IntN(100)
	}

	return total
}

func calculoPesado() {
	time.Sleep(500 * time.Millisecond)
	for i := 0; i < 500_000; i++ {
		_ = i * i
	}
}
