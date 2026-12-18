package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var (
		cache = NewCache()
		wg    sync.WaitGroup
	)

	wg.Add(4)

	cache.dados["k"] = "v"

	go func() {
		defer wg.Done()
		logf("Goroutine 1: chama o Get")
		_, _ = cache.Get("k")
		logf("Goroutine 1: recebeu o Get")

	}()

	go func() {
		defer wg.Done()
		time.Sleep(time.Millisecond * 10)
		logf("Goroutine 2: chama o Get")
		_, _ = cache.Get("k")
		logf("Goroutine 2: recebeu o Get")

	}()

	go func() {
		defer wg.Done()
		time.Sleep(time.Millisecond * 20)
		logf("Goroutine 3: chama o Set")
		cache.Set("k", "v2")
		logf("Goroutine 3: recebeu o Set")

	}()

	go func() {
		defer wg.Done()
		time.Sleep(time.Millisecond * 300)
		logf("Goroutine 4: chama o Get")
		_, _ = cache.Get("k")
		logf("Goroutine 4: recebeu o Get")

	}()

	wg.Wait()
	logf("Fim")
}

type Cache struct {
	dados map[string]any
	// RwMutex - Permite ter mais de um goroutine lendo
	mu sync.RWMutex
}

func NewCache() *Cache {
	return &Cache{
		dados: make(map[string]any),
	}
}

func (c *Cache) Set(chave string, valor any) {
	logf("Set: Tentativa de Escrita (Lock)")
	c.mu.Lock()
	logf("Set: Lock adquirido")
	defer c.mu.Unlock()
	logf("Set: Lock adquirido")
	time.Sleep(time.Millisecond * 300)
	c.dados[chave] = valor
	fmt.Printf("Valor %v armazenado no cache com a chave %s\n", valor, chave)
	logf("Set: Unlock (escrita finalizada)")
}

func (c *Cache) Get(chave string) (any, bool) {
	logf("Get: Tentativa de Escrita (RLock)")
	c.mu.RLock()
	logf("Get: RLock adquirido")

	defer c.mu.RUnlock()
	logf("Get: RUnlock (leitura finalizada)")
	time.Sleep(time.Millisecond * 100)
	valor, ok := c.dados[chave]

	return valor, ok
}

var start = time.Now()

func logf(mensagem string) {
	fmt.Printf("[%4d ms] %s\n", time.Since(start).Milliseconds(), mensagem)
}
