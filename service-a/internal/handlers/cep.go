package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/jonilsonds9/goexpert-desafio-labs-otel-service-a/internal/domain"
	"github.com/jonilsonds9/goexpert-desafio-labs-otel-service-a/internal/utils"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

type CEPHandler struct {
	httpClient  *http.Client
	serviceBURL string
}

func NewCEPHandler(httpClient *http.Client, serviceBURL string) http.Handler {
	return &CEPHandler{
		httpClient:  httpClient,
		serviceBURL: serviceBURL,
	}
}

func (h *CEPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	tracer := otel.Tracer("service-a")
	ctx, span := tracer.Start(r.Context(), "input-cep")
	defer span.End()

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req domain.CEPRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity)
		return
	}
	defer r.Body.Close()

	cep := strings.TrimSpace(req.CEP)
	if !utils.IsValidCEP(cep) {
		http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity)
		return
	}

	// Forward request to Service B with trace context
	requestBody, err := json.Marshal(domain.CEPRequest{CEP: cep})
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	serviceBReq, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		h.serviceBURL+"/api/weather",
		bytes.NewBuffer(requestBody),
	)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	serviceBReq.Header.Set("Content-Type", "application/json")

	// Propagate trace context
	otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(serviceBReq.Header))

	resp, err := h.httpClient.Do(serviceBReq)
	if err != nil {
		http.Error(w, "error communicating with service B", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	// Read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		http.Error(w, "error reading response from service B", http.StatusInternalServerError)
		return
	}

	// Forward the status code and response from Service B
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	_, _ = w.Write(body)
}
