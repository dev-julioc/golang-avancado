package main

import "fmt"

type (
	Cache[K comparable, V any] struct {
		dados map[K]V
	}
)

func NovoCache[K comparable, V any]() *Cache[K, V] {
	return &Cache[K, V]{
		dados: make(map[K]V),
	}
}

func (c *Cache[K, V]) Set(chave K, valor V) {
	c.dados[chave] = valor
}

func (c *Cache[K, V]) Get(chave K) (V, bool) {
	valor, ok := c.dados[chave]
	return valor, ok
}

func main() {
	cache := NovoCache[string, int]()

	cache.Set("Teste", 10)

	v, ok := cache.Get("Teste")
	if ok {
		fmt.Println(v)
	}

}
