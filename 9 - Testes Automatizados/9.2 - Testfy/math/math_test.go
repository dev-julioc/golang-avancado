package math

import (
	"testing"

	"github.com/dev-julioc/golang-avancado-ia/teste-automatizado/introducao/erros"
	"github.com/stretchr/testify/assert"
)

func TestMedia(t *testing.T) {
	// Table test
	// Validar varios casos na mesma funcao
	testes := []struct {
		nome           string
		input          []float64
		outputEsperado float64
		erroEsperado   error
	}{
		{
			nome:           "lista normal",
			input:          []float64{10, 20, 30},
			outputEsperado: 20,
			erroEsperado:   nil,
		},
		{
			nome:           "lista vazia",
			input:          []float64{},
			outputEsperado: 0,
			erroEsperado:   erros.ErroListaVazia,
		},
		{
			nome:           "todos iguais",
			input:          []float64{5, 5, 5, 5},
			outputEsperado: 5,
			erroEsperado:   nil,
		},
	}

	for _, tt := range testes {
		t.Run(tt.nome, func(t *testing.T) {
			output, err := Media(tt.input)

			if tt.erroEsperado != nil {
				assert.ErrorIs(
					t,
					err,
					tt.erroEsperado,
					"era esperado erro %v para entrada %v",
					tt.erroEsperado,
					tt.input,
				)
			} else {
				assert.NoError(
					t,
					err,
					"não era esperado erro para a entrada %v",
					tt.input,
				)
			}

			assert.Equal(
				t,
				tt.outputEsperado,
				output,
				"Média(%v) retornou %v: esperado %v",
				tt.input,
				output,
				tt.outputEsperado,
			)
		})
	}
}
