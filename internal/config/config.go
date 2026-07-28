// Package config centralizes application configuration read from the
// environment. Keeping it in one place is itself a small but valuable habit:
// every other package receives plain values instead of reading os.Getenv.
package config

import "os"

// Config holds all runtime settings.
type Config struct {
	Port    string // HTTP port
	Backend string // repository backend, e.g. "memory"
	OneRM   string // 1RM formula strategy: "epley", "brzycki", "lombardi"
}

// Load reads configuration from the environment, applying defaults.
func Load() Config {
	return Config{
		Port:    getenv("PORT", "8080"),
		Backend: getenv("STORE", "memory"),
		OneRM:   getenv("ONERM_FORMULA", "epley"),
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
