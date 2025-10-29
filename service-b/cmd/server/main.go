package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/jonilsonds9/goexpert-desafio-labs-otel-service-b/configs"
	"github.com/jonilsonds9/goexpert-desafio-labs-otel-service-b/internal/clients/openweathermap"
	"github.com/jonilsonds9/goexpert-desafio-labs-otel-service-b/internal/clients/viacep"
	"github.com/jonilsonds9/goexpert-desafio-labs-otel-service-b/internal/clients/weatherapi"
	"github.com/jonilsonds9/goexpert-desafio-labs-otel-service-b/internal/handlers"
	"github.com/jonilsonds9/goexpert-desafio-labs-otel-service-b/internal/telemetry"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func main() {
	cfg := configs.LoadConfig()

	// Initialize OpenTelemetry
	otelCollectorURL := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	if otelCollectorURL == "" {
		otelCollectorURL = "localhost:4317"
	}

	serviceName := os.Getenv("OTEL_SERVICE_NAME")
	if serviceName == "" {
		serviceName = "service-b"
	}

	shutdown := telemetry.InitTracer(serviceName, otelCollectorURL)
	defer func() {
		if err := shutdown(context.Background()); err != nil {
			log.Printf("Error shutting down tracer provider: %v", err)
		}
	}()

	httpClient := &http.Client{
		Timeout:   10 * time.Second,
		Transport: otelhttp.NewTransport(http.DefaultTransport),
	}

	viaCEPClient := viacep.NewClient(httpClient)
	geoClient := openweathermap.NewClient(httpClient, cfg.OpenWeatherMapAPIKey)
	weatherClient := weatherapi.NewClient(httpClient, cfg.WeatherAPIKey)

	mux := http.NewServeMux()
	mux.Handle("/api/weather", handlers.NewWeatherHandler(viaCEPClient, geoClient, weatherClient))

	// Root endpoint
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("Weather API is running"))
	})

	// Wrap with OTEL instrumentation
	handler := otelhttp.NewHandler(mux, "service-b")

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: logRequests(handler),
	}

	// Handle graceful shutdown
	go func() {
		log.Printf("Service B starting on port %s", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited")
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}
