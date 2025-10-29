package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/jonilsonds9/goexpert-desafio-labs-otel-service-b/internal/clients/openweathermap"
	"github.com/jonilsonds9/goexpert-desafio-labs-otel-service-b/internal/clients/viacep"
	"github.com/jonilsonds9/goexpert-desafio-labs-otel-service-b/internal/clients/weatherapi"
	"github.com/jonilsonds9/goexpert-desafio-labs-otel-service-b/internal/domain"
	"github.com/jonilsonds9/goexpert-desafio-labs-otel-service-b/internal/utils"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

type WeatherHandler struct {
	viaCEP     viacep.Client
	geoClient  openweathermap.Client
	weatherAPI weatherapi.Client
}

func NewWeatherHandler(viaCEP viacep.Client, geoClient openweathermap.Client, weather weatherapi.Client) http.Handler {
	return &WeatherHandler{viaCEP: viaCEP, geoClient: geoClient, weatherAPI: weather}
}

func (h *WeatherHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	tracer := otel.Tracer("service-b")
	ctx, span := tracer.Start(r.Context(), "weather-request")
	defer span.End()

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req domain.WeatherRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity)
		return
	}
	defer r.Body.Close()

	cep := strings.TrimSpace(req.CEP)

	ctx, cancel := contextWithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Span para busca de CEP (conforme solicitado no README)
	ctx, spanCEP := tracer.Start(ctx, "busca-cep")
	addr, status, err := h.viaCEP.ConsultCEP(ctx, cep)
	if err != nil || status >= 400 || addr == nil || addr.Erro {
		spanCEP.RecordError(err)
		spanCEP.End()
		http.Error(w, "can not find zipcode", http.StatusNotFound)
		return
	}
	spanCEP.SetAttributes(attribute.String("localidade", addr.Localidade))
	spanCEP.End()

	// Obter coordenadas (sem span separado, faz parte da busca)
	geoLocation, statusGeo, err := h.geoClient.GetCoordinates(ctx, addr.Localidade, "BR")
	if err != nil || statusGeo >= 400 || geoLocation == nil {
		http.Error(w, "can not find zipcode", http.StatusNotFound)
		return
	}

	// Span para busca de temperatura (conforme solicitado no README)
	ctx, spanTemp := tracer.Start(ctx, "busca-temperatura")
	tempC, statusW, err := h.weatherAPI.CurrentTempCByCoords(ctx, geoLocation.Lat, geoLocation.Lon)
	if err != nil || statusW >= 400 {
		spanTemp.RecordError(err)
		spanTemp.End()
		http.Error(w, "can not find zipcode", http.StatusNotFound)
		return
	}
	spanTemp.SetAttributes(attribute.Float64("temperatura_celsius", tempC))
	spanTemp.End()

	resp := domain.WeatherResponse{
		City:  addr.Localidade,
		TempC: tempC,
		TempF: utils.CelsiusToFahrenheit(tempC),
		TempK: utils.CelsiusToKelvin(tempC),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}

func contextWithTimeout(ctx context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, d)
}
