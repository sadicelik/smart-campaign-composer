// Package config reads runtime settings from the environment.
package config

import (
	"os"
	"strings"
)

type Config struct {
	DatabaseURL  string
	AnthropicKey string // empty → fake LLM
	Model        string
	ProviderURL  string
	Addr         string
	AllowedHosts []string // ALLOWED_HOSTS, comma-separated, in addition to localhost
}

func Load() Config {
	return Config{
		DatabaseURL:  env("DATABASE_URL", "postgres://scc:scc@localhost:5432/scc?sslmode=disable"),
		AnthropicKey: os.Getenv("ANTHROPIC_API_KEY"),
		Model:        env("ANTHROPIC_MODEL", "claude-opus-5-5"),
		ProviderURL:  env("PROVIDER_URL", "http://localhost:9090"),
		Addr:         env("ADDR", ":8000"),
		AllowedHosts: strings.FieldsFunc(strings.ToLower(os.Getenv("ALLOWED_HOSTS")), func(r rune) bool { return r == ',' || r == ' ' }),
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
