package config

import (
	"errors"
	"net/url"
	"os"
	"strings"
)

type Config struct {
	Addr        string
	BaseURL     string
	DatabaseURL string
}

func Load() (Config, error) {
	cfg := Config{
		Addr:        getEnv("APP_ADDR", ":8080"),
		BaseURL:     strings.TrimRight(getEnv("APP_BASE_URL", "http://localhost:8080"), "/"),
		DatabaseURL: normalizeDSN(os.Getenv("DATABASE_URL")),
	}

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}

	if _, err := url.ParseRequestURI(cfg.BaseURL); err != nil {
		return Config{}, errors.New("APP_BASE_URL must be a valid absolute URL")
	}

	return cfg, nil
}

// normalizeDSN rewrites the libpq/node-postgres TLS aliases that pgx rejects.
// Hosting providers hand out `sslmode=no-verify`, which means "encrypt but do
// not verify the certificate"; pgx spells that `require`.
func normalizeDSN(raw string) string {
	value := strings.TrimSpace(raw)
	if value == "" {
		return value
	}
	return strings.ReplaceAll(value, "sslmode=no-verify", "sslmode=require")
}

func getEnv(key string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}
