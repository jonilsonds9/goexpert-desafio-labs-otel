package main

import (
	"log"
	"net/http"
	"time"

	"github.com/jonilsonds9/goexpert-desafio-labs-otel-service-a/configs"
	"github.com/jonilsonds9/goexpert-desafio-labs-otel-service-a/internal/handlers"
)

func main() {
	cfg := configs.LoadConfig()

	httpClient := &http.Client{Timeout: 10 * time.Second}

	mux := http.NewServeMux()
	mux.Handle("/api/cep", handlers.NewCEPHandler(httpClient, cfg.ServiceBURL))

	// Root endpoint
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("Service A is running"))
	})

	log.Printf("Service A starting on port %s", cfg.Port)
	addr := ":" + cfg.Port
	if err := http.ListenAndServe(addr, logRequests(mux)); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}
