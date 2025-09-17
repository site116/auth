package config

import "os"

// Config contains the runtime configuration for the service.
type Config struct {
	HTTPAddr    string
	DatabaseURL string
}

// Load reads configuration from environment variables.
// Defaults: HTTP_ADDR=":8080" and DATABASE_URL="postgres://postgres:postgres@localhost:5432/auth?sslmode=disable".
func Load() Config {
	cfg := Config{
		HTTPAddr:    getEnv("HTTP_ADDR", ":8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/auth?sslmode=disable"),
	}
	return cfg
}

func getEnv(key, def string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return def
}
