package config

import (
	"fmt"
	"os"
	"strings"
)

// Config holds all required runtime settings for the VibeKotha API.
// Every field is populated from environment variables; Load returns an error
// if any required variable is absent or empty.
type Config struct {
	Port            string
	DatabaseURL     string
	AllowedOrigins  []string
	CookieSigningKey string
}

// Load reads and validates required environment variables.
// Returns an error naming the first missing variable.
func Load() (*Config, error) {
	required := []string{"PORT", "DATABASE_URL", "ALLOWED_ORIGINS", "COOKIE_SIGNING_KEY"}
	for _, name := range required {
		if os.Getenv(name) == "" {
			return nil, fmt.Errorf("required env var missing: %s", name)
		}
	}

	origins := strings.Split(os.Getenv("ALLOWED_ORIGINS"), ",")
	for i := range origins {
		origins[i] = strings.TrimSpace(origins[i])
	}

	return &Config{
		Port:            os.Getenv("PORT"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		AllowedOrigins:  origins,
		CookieSigningKey: os.Getenv("COOKIE_SIGNING_KEY"),
	}, nil
}
