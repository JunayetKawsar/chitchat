package config_test

import (
	"os"
	"testing"

	"github.com/vibekotha/api/internal/config"
)

func TestLoad_MissingPort(t *testing.T) {
	os.Unsetenv("PORT")
	os.Setenv("DATABASE_URL", "postgres://x")
	os.Setenv("ALLOWED_ORIGINS", "https://vibekotha.pages.dev")
	os.Setenv("COOKIE_SIGNING_KEY", "test-key")
	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error for missing PORT, got nil")
	}
	if err.Error() != "required env var missing: PORT" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLoad_MissingDatabaseURL(t *testing.T) {
	os.Setenv("PORT", "8080")
	os.Unsetenv("DATABASE_URL")
	os.Setenv("ALLOWED_ORIGINS", "https://vibekotha.pages.dev")
	os.Setenv("COOKIE_SIGNING_KEY", "test-key")
	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error for missing DATABASE_URL, got nil")
	}
	if err.Error() != "required env var missing: DATABASE_URL" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLoad_Valid(t *testing.T) {
	os.Setenv("PORT", "8080")
	os.Setenv("DATABASE_URL", "postgres://user:pass@host:5432/db")
	os.Setenv("ALLOWED_ORIGINS", "https://vibekotha.pages.dev,https://localhost:5173")
	os.Setenv("COOKIE_SIGNING_KEY", "test-signing-key-at-least-32bytes!")
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != "8080" {
		t.Errorf("port: got %q want %q", cfg.Port, "8080")
	}
	if len(cfg.AllowedOrigins) != 2 {
		t.Errorf("allowed origins: got %d want 2", len(cfg.AllowedOrigins))
	}
	if cfg.CookieSigningKey == "" {
		t.Error("cookie signing key should not be empty")
	}
}
