package config

import (
	"strings"
	"testing"
	"time"
)

func TestLoadDefaultsAndOverrides(t *testing.T) {
	t.Setenv("BLUETTI_APP_KEY", "key")
	t.Setenv("BLUETTI_APP_SECRET", "secret")
	t.Setenv("PORT", "9999")
	t.Setenv("POLL_INTERVAL", "2s")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AppKey != "key" || cfg.AppSecret != "secret" || cfg.Port != 9999 {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	if cfg.PollInterval.String() != "2s" {
		t.Fatalf("unexpected durations: %+v", cfg)
	}
}

func TestLoadDefaults(t *testing.T) {
	t.Setenv("BLUETTI_APP_KEY", "key")
	t.Setenv("BLUETTI_APP_SECRET", "secret")
	t.Setenv("PORT", "")
	t.Setenv("POLL_INTERVAL", "")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 9198 || cfg.PollInterval != time.Minute {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

func TestLoadValidation(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want string
	}{
		{name: "missing credentials", want: "required"},
		{name: "invalid duration", env: map[string]string{"BLUETTI_APP_KEY": "key", "BLUETTI_APP_SECRET": "secret", "POLL_INTERVAL": "nope"}, want: "duration"},
		{name: "non-positive duration", env: map[string]string{"BLUETTI_APP_KEY": "key", "BLUETTI_APP_SECRET": "secret", "POLL_INTERVAL": "0s"}, want: "positive"},
		{name: "invalid port", env: map[string]string{"BLUETTI_APP_KEY": "key", "BLUETTI_APP_SECRET": "secret", "PORT": "0"}, want: "port"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, name := range []string{"BLUETTI_APP_KEY", "BLUETTI_APP_SECRET", "PORT", "POLL_INTERVAL"} {
				t.Setenv(name, "")
			}
			for name, value := range tt.env {
				t.Setenv(name, value)
			}
			_, err := Load()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want substring %q", err, tt.want)
			}
		})
	}
}

func TestLoadDoesNotDependOnProcessEnvironment(t *testing.T) {
	for _, name := range []string{"BLUETTI_APP_KEY", "BLUETTI_APP_SECRET"} {
		t.Setenv(name, "")
	}
	if _, err := Load(); err == nil {
		t.Fatal("expected missing credentials error")
	}
}
