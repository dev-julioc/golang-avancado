package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/pprof"
	"time"
)

func main() {
	pprofMux := http.NewServeMux()

	pprofMux.HandleFunc("/debug/pprof", pprof.Index)
	pprofMux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	pprofMux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	pprofMux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	pprofMux.HandleFunc("/debug/pprof/trace", pprof.Trace)

	go func() {
		log.Println("pprof ouvindo em :6060")
		if err := http.ListenAndServe(":6060", pprofMux); err != nil {
			log.Println("erro no servidor de pprof:", err)
		}
	}()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Olá! Tente chamar /work para gerar carga de CPU")
	})

	http.HandleFunc("/work", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		result := trabalhoPesado()
		duracao := time.Since(start)

		fmt.Fprintln(w, "Trabalho pesado concluido\n")
		fmt.Fprintf(w, "Resultado: %d\n", result)
		fmt.Fprintf(w, "Demorou: %s\n", duracao)
	})

	log.Println("app ouvindo em :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}

}

func trabalhoPesado() int {
	// Ficou faltando aqui
	return 1
}
