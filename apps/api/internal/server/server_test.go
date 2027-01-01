package server_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/vibekotha/api/internal/config"
	"github.com/vibekotha/api/internal/server"
)

func testCfg() *config.Config {
	return &config.Config{
		Port:             "0",
		DatabaseURL:      "postgres://x",
		AllowedOrigins:   []string{"https://localhost:5173"},
		CookieSigningKey: "test-key",
	}
}

func TestHealthz_Returns200(t *testing.T) {
	s := server.New(testCfg(), nil)
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("got %d want 200", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("content-type: got %q want application/json", ct)
	}
}

func TestHealthz_NoSecretsInBody(t *testing.T) {
	s := server.New(testCfg(), nil)
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, req)
	body := w.Body.String()
	for _, forbidden := range []string{"DATABASE_URL", "password", "secret", "token"} {
		if strings.Contains(strings.ToLower(body), strings.ToLower(forbidden)) {
			t.Errorf("healthz body contains forbidden word %q: %s", forbidden, body)
		}
	}
}

func TestReadyz_NilPool_Returns503(t *testing.T) {
	s := server.New(testCfg(), nil)
	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("got %d want 503", w.Code)
	}
}
