// Acordar varias goroutines de uma vez
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var (
		qntdWorkers = 4
		trava       = NovaTrava()
		wg          sync.WaitGroup
	)

	wg.Add(qntdWorkers)

	for i := 1; i <= qntdWorkers; i++ {
		go worker(i, trava, &wg)
	}

	time.Sleep(time.Second * 2)
	trava.mu.Lock()
	trava.liberada = true
	logf("Trava liberada.\n")
	trava.cond.Broadcast()
	trava.mu.Unlock()

	wg.Wait()
}

type Trava struct {
	liberada bool
	mu       sync.Mutex
	cond     *sync.Cond
}

func NovaTrava() *Trava {
	t := &Trava{}
	t.cond = sync.NewCond(&t.mu)
	return t
}

var start = time.Now()

func logf(mensagem string) {
	fmt.Printf("[%4d ms] %s", time.Since(start).Milliseconds(), mensagem)
}

func worker(id int, t *Trava, wg *sync.WaitGroup) {
	defer wg.Done()

	t.mu.Lock()

	for !t.liberada {
		logf(fmt.Sprintf("Worker %d aguardando a trava liberar...\n", id))
		t.cond.Wait()
	}

	t.mu.Unlock()

	logf(fmt.Sprintf("Worker %d executando...\n", id))
	time.Sleep(time.Second * 5)
}
