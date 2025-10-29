package handlers

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCEPHandler_InvalidMethod(t *testing.T) {
	handler := NewCEPHandler(&http.Client{}, "http://localhost:8080")

	req := httptest.NewRequest(http.MethodGet, "/api/cep", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status %d, got %d", http.StatusMethodNotAllowed, w.Code)
	}
}

func TestCEPHandler_InvalidJSON(t *testing.T) {
	handler := NewCEPHandler(&http.Client{}, "http://localhost:8080")

	req := httptest.NewRequest(http.MethodPost, "/api/cep", bytes.NewBufferString("invalid json"))
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("Expected status %d, got %d", http.StatusUnprocessableEntity, w.Code)
	}
}

func TestCEPHandler_InvalidCEP(t *testing.T) {
	handler := NewCEPHandler(&http.Client{}, "http://localhost:8080")

	testCases := []struct {
		name string
		body string
	}{
		{"Too short", `{"cep":"123"}`},
		{"Too long", `{"cep":"012345678"}`},
		{"With dash", `{"cep":"01153-000"}`},
		{"With letters", `{"cep":"0115300A"}`},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/cep", bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			handler.ServeHTTP(w, req)

			if w.Code != http.StatusUnprocessableEntity {
				t.Errorf("Expected status %d, got %d", http.StatusUnprocessableEntity, w.Code)
			}

			if !bytes.Contains(w.Body.Bytes(), []byte("invalid zipcode")) {
				t.Errorf("Expected error message 'invalid zipcode', got %s", w.Body.String())
			}
		})
	}
}
