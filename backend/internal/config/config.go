// Package config loads the runtime configuration of the Go API from the
// environment. Only Phase 1 settings are read here; LLM and database settings
// are added with their own tasks.
package config

import (
	"fmt"
	"os"
	"strconv"
)

const defaultPort = 8080

// Config holds the runtime settings of the API.
type Config struct {
	Port int
}

// Load reads the configuration from environment variables. An unset PORT falls
// back to 8080; a PORT that is not an integer between 1 and 65535 is an error.
func Load() (Config, error) {
	return loadFrom(os.Getenv)
}

func loadFrom(getenv func(string) string) (Config, error) {
	port := defaultPort
	if raw := getenv("PORT"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			return Config{}, fmt.Errorf("invalid PORT %q: must be an integer: %w", raw, err)
		}
		if parsed < 1 || parsed > 65535 {
			return Config{}, fmt.Errorf("invalid PORT %d: must be between 1 and 65535", parsed)
		}
		port = parsed
	}
	return Config{Port: port}, nil
}
