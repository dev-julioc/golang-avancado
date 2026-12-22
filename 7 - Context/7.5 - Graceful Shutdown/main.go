// Graceful shutdown é para manter o programa rodando mesmo fechando o terminal
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo"
)

func main() {
	e := echo.New()

	e.GET("/slow", func(ctx echo.Context) error {
		time.Sleep(time.Second * 5)

		return ctx.String(http.StatusOK, "Retornou dps de 5 segundos")
	})

	e.GET("/fast", func(ctx echo.Context) error {
		return ctx.String(http.StatusOK, "Retornou")
	})

	go func() {
		if err := e.Start(":8080"); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Erro fatal: %s", err.Error())
		}
	}()

	fmt.Println("Servidor iniciado")

	quit := make(chan os.Signal, 1)

	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	<-quit
	fmt.Println("Iniciando shutdown")

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	if err := e.Shutdown(ctx); err != nil {
		log.Fatalf("Erro no shutdown %s", err.Error())
	}
	// mesmo dando um control c no terminal, a requisição continua até terminar os 10 segundos
}
