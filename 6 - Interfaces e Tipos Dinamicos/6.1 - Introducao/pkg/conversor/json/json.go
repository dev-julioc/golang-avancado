package json

import "encoding/json"

type ConversorJSON struct{}

func (cj ConversorJSON) Converter(dados string) (map[string]any, error) {
	var resultado map[string]any
	err := json.Unmarshal([]byte(dados), &resultado)
	return resultado, err
}

func (cj ConversorJSON) Formato() string {
	return "JSON"
}
