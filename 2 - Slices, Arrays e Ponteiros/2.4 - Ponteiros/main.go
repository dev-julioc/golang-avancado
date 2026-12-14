package main

import "fmt"

func main() {
	var a int = 10
	var b *int = &a

	fmt.Println("Variavel a: ", &a)
	fmt.Println("Variavel b: ", *b)

	pessoa := NovaPessoa("Julio", 30)

	fmt.Println(pessoa.Nome, pessoa.Idade, pessoa.Telefone())

	pessoa.AtualizarIdade(31)
	pessoa.AtualizarTelefone("40028922")

	fmt.Println(pessoa.Nome, pessoa.Idade, pessoa.Telefone())
}

type Pessoa struct {
	Nome     string
	Idade    int
	telefone *string
}

func NovaPessoa(nome string, idade int) Pessoa {
	return Pessoa{
		Nome:  nome,
		Idade: idade,
	}
}

func (p Pessoa) Telefone() string {
	if p.telefone == nil {
		return ""
	}

	return *p.telefone
}

func (p *Pessoa) AtualizarIdade(idade int) {
	p.Idade = idade
}

func (p *Pessoa) AtualizarTelefone(telefone string) {
	p.telefone = &telefone
}
