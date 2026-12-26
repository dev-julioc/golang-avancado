package utils

import (
	"context"
	"fmt"
	"time"

	"github.com/dev-julioc/golang-avancado-ia/teste-automatizado/contextos/erros"
)

type ctxKey string

const UserIDKey = "userID"

func BuscarDados(ctx context.Context, delay time.Duration) (string, error) {
	// Valida valor obrigatório

	userID, ok := ctx.Value(UserIDKey).(string)
	if !ok || userID == "" {
		return "", erros.ErroUserIDObrigatorio
	}

	// Valida que o contexto tem deadline configurado
	if _, ok := ctx.Deadline(); !ok {
		return "", erros.ErroDeadlineObrigatorio
	}

	// Executa trabalho respeitando cancel/timeout
	select {
	case <-time.After(delay): // Simula serviço demorando
		return fmt.Sprintf("dados fictícios recuperados para o usuário %s", userID), nil
	case <-ctx.Done(): // cancel /timeout
		return "", ctx.Err()
	}
}
