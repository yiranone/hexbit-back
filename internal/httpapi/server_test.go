package httpapi

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"hexbit-back/internal/store"
)

func TestLiveEndpoint(t *testing.T) {
	handler := New(nil, &store.Store{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, false)
	request := httptest.NewRequest(http.MethodGet, "/health/live", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(response.Body.String(), `"status":"ok"`) {
		t.Fatalf("unexpected response: %s", response.Body.String())
	}
}

func TestCORSPreflight(t *testing.T) {
	handler := New(nil, &store.Store{}, slog.New(slog.NewTextHandler(io.Discard, nil)), []string{"http://localhost:5173"}, false)
	request := httptest.NewRequest(http.MethodOptions, "/api/v1/instances", nil)
	request.Header.Set("Origin", "http://localhost:5173")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
	}
	if response.Header().Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
		t.Fatalf("missing CORS response headers: %#v", response.Header())
	}
}

func TestRejectsTrailingJSON(t *testing.T) {
	handler := New(nil, &store.Store{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, false)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"a@example.com","password":"password"} trailing`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}
