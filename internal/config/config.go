// Package config loads and validates process configuration from environment
// variables. No credentials are baked into source; every secret comes from the
// environment at startup.
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config is the resolved runtime configuration for the server.
type Config struct {
	Addr           string
	DBPath         string
	TokenTTL       time.Duration
	WorkerInterval time.Duration
	LogLevel       string
	ShutdownGrace  time.Duration
}

// Default returns the configuration populated with safe defaults.
func Default() Config {
	return Config{
		Addr:           ":8080",
		DBPath:         "./data/linguaflow.db",
		TokenTTL:       24 * time.Hour,
		WorkerInterval: 5 * time.Second,
		LogLevel:       "info",
		ShutdownGrace:  10 * time.Second,
	}
}

// Load reads configuration from the environment, applying defaults where a
// variable is absent, and validates the result.
func Load() (Config, error) {
	cfg := Default()
	if v := os.Getenv("LINGUAFLOW_ADDR"); v != "" {
		cfg.Addr = v
	}
	if v := os.Getenv("LINGUAFLOW_DB_PATH"); v != "" {
		cfg.DBPath = v
	}
	if v := os.Getenv("LINGUAFLOW_TOKEN_TTL"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("config: LINGUAFLOW_TOKEN_TTL: %w", err)
		}
		cfg.TokenTTL = d
	}
	if v := os.Getenv("LINGUAFLOW_WORKER_INTERVAL"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("config: LINGUAFLOW_WORKER_INTERVAL: %w", err)
		}
		cfg.WorkerInterval = d
	}
	if v := os.Getenv("LINGUAFLOW_LOG_LEVEL"); v != "" {
		cfg.LogLevel = v
	}
	if v := os.Getenv("LINGUAFLOW_SHUTDOWN_GRACE"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("config: LINGUAFLOW_SHUTDOWN_GRACE: %w", err)
		}
		cfg.ShutdownGrace = d
	}
	return cfg, cfg.Validate()
}

// Validate checks the resolved configuration for structural errors.
func (c Config) Validate() error {
	if c.Addr == "" {
		return fmt.Errorf("config: address is empty")
	}
	if c.DBPath == "" {
		return fmt.Errorf("config: db path is empty")
	}
	if c.TokenTTL <= 0 {
		return fmt.Errorf("config: token ttl must be positive")
	}
	if c.WorkerInterval <= 0 {
		return fmt.Errorf("config: worker interval must be positive")
	}
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("config: unknown log level %q", c.LogLevel)
	}
	if c.ShutdownGrace <= 0 {
		return fmt.Errorf("config: shutdown grace must be positive")
	}
	return nil
}

// ParsePositiveInt is a small helper used by callers that need a numeric
// environment variable, kept here so numeric parsing lives beside the rest of
// the configuration code.
func ParsePositiveInt(name, raw string, fallback int) (int, error) {
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("config: %s: %w", name, err)
	}
	if value <= 0 {
		return 0, fmt.Errorf("config: %s must be positive", name)
	}
	return value, nil
}
