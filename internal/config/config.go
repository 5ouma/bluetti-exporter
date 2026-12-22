package config

import (
	"errors"
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
)

// Stores the exporter configuration loaded from the environment.
type Config struct {
	AppKey       string        `env:"BLUETTI_APP_KEY"`
	AppSecret    string        `env:"BLUETTI_APP_SECRET"`
	Port         int           `env:"PORT" envDefault:"9198"`
	PollInterval time.Duration `env:"POLL_INTERVAL" envDefault:"1m"`
}

// Loads exporter settings from environment variables and validates them.
func Load() (Config, error) {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return Config{}, fmt.Errorf("parse environment: %w", err)
	}
	if cfg.AppKey == "" || cfg.AppSecret == "" {
		return Config{}, errors.New("BLUETTI_APP_KEY and BLUETTI_APP_SECRET are required")
	}
	if err := ValidatePort(cfg.Port); err != nil {
		return Config{}, err
	}
	if cfg.PollInterval <= 0 {
		return Config{}, errors.New("poll interval must be positive")
	}
	return cfg, nil
}

// Validates whether port is a valid TCP port number.
func ValidatePort(port int) error {
	if port < 1 || port > 65535 {
		return errors.New("port must be between 1 and 65535")
	}
	return nil
}
