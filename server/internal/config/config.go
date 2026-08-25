// Package config loads runtime configuration from environment variables (and
// a local .env file in development) and fails fast on missing or weak values.
package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config carries every runtime setting the API needs. Values are read once at
// startup and passed down explicitly — no package-level globals.
type Config struct {
	Addr   string // listen address, e.g. ":8080"
	Env    string // "dev" | "prod"
	WebURL string // origin of the frontend, used to build invite links

	// The app connects as the restricted taskflow_app role (DML only, subject
	// to row-level security); migrations run as the owning taskflow_owner role.
	DatabaseURL        string
	MigrateDatabaseURL string

	JWTSecret       []byte
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration

	AllowedOrigins []string
	CookieSecure   bool
}

// Load reads configuration from the environment. A .env file in the working
// directory is loaded first (ignored when absent, e.g. in production) and real
// environment variables take precedence over it.
func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		Addr:               envOr("ADDR", ":8080"),
		Env:                envOr("ENV", "dev"),
		WebURL:             strings.TrimRight(envOr("WEB_URL", "http://localhost:3000"), "/"),
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		MigrateDatabaseURL: os.Getenv("MIGRATE_DATABASE_URL"),
		JWTSecret:          []byte(os.Getenv("JWT_SECRET")),
		AccessTokenTTL:     15 * time.Minute,
		RefreshTokenTTL:    30 * 24 * time.Hour,
		AllowedOrigins:     splitCSV(os.Getenv("ALLOWED_ORIGINS")),
		CookieSecure:       envOr("ENV", "dev") == "prod",
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("config: DATABASE_URL is required")
	}
	if cfg.MigrateDatabaseURL == "" {
		cfg.MigrateDatabaseURL = cfg.DatabaseURL
	}
	if len(cfg.JWTSecret) < 32 {
		return nil, fmt.Errorf("config: JWT_SECRET must be at least 32 bytes")
	}
	if len(cfg.AllowedOrigins) == 0 && cfg.Env != "prod" {
		cfg.AllowedOrigins = []string{"http://localhost:3000"}
	}
	return cfg, nil
}

// IsProd reports whether the server runs with production settings.
func (c *Config) IsProd() bool { return c.Env == "prod" }

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func splitCSV(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
