// Package config reads runtime settings from the environment.
package config

import "os"

type Config struct {
	DatabaseURL  string
	AnthropicKey string // empty → fake LLM
	Model        string
	ProviderURL  string
	Addr         string
}

func Load() Config {
	return Config{
		DatabaseURL:  env("DATABASE_URL", "postgres://scc:scc@localhost:5432/scc?sslmode=disable"),
		AnthropicKey: os.Getenv("ANTHROPIC_API_KEY"),
		Model:        env("ANTHROPIC_MODEL", "claude-opus-5-5"),
		ProviderURL:  env("PROVIDER_URL", "http://localhost:9090"),
		Addr:         env("ADDR", ":8000"),
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
