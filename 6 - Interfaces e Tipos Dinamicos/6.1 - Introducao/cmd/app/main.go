package main

import (
	"github.com/dev-julioc/golang-avancado-ia/interfaces-tipos-dinamicos/introducao/pkg/conversor"
	"github.com/dev-julioc/golang-avancado-ia/interfaces-tipos-dinamicos/introducao/pkg/conversor/json"
	"github.com/dev-julioc/golang-avancado-ia/interfaces-tipos-dinamicos/introducao/pkg/conversor/xml"
)

func main() {
	gerenciador := conversor.NovoGerenciador()
	gerenciador.RegistrarConversor(json.ConversorJSON{})
	gerenciador.RegistrarConversor(xml.ConversorXML{})

	dadosJSON := `{
			"pessoa":{
				"nome":"João",
				"idade":30
			}
	}`

	dadosXML := `
			<Pessoa>
				<Nome>João</Nome>
				<Idade>30</Idade>
			</Pessoa>
		`

	gerenciador.Processar("JSON", dadosJSON)
	gerenciador.Processar("XML", dadosXML)
}
