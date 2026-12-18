package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {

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

	c.dados[chave] = valor
	fmt.Printf("Valor %v armazenado no cache com a chave %s\n", valor, chave)
}

func (c *Cache) Get(chave string) (any, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	valor, ok := c.dados[chave]

	return valor, ok
}

var start = time.Now()

func logf(mensagem string) {
	fmt.Printf("[%4d ms] %s", time.Since(start).Milliseconds(), mensagem)
}
