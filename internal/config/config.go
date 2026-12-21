package config

import (
	"errors"
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	AppKey        string        `env:"BLUETTI_APP_KEY"`
	AppSecret     string        `env:"BLUETTI_APP_SECRET"`
	ListenAddress string        `env:"LISTEN_ADDRESS" envDefault:":9198"`
	PollInterval  time.Duration `env:"POLL_INTERVAL" envDefault:"1m"`
}

func Load() (Config, error) {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return Config{}, fmt.Errorf("parse environment: %w", err)
	}
	if cfg.AppKey == "" || cfg.AppSecret == "" {
		return Config{}, errors.New("BLUETTI_APP_KEY and BLUETTI_APP_SECRET are required")
	}
	if cfg.PollInterval <= 0 {
		return Config{}, errors.New("poll interval must be positive")
	}
	return cfg, nil
}
