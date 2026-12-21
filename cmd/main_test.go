package main

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strconv"
	"testing"
	"time"

	"github.com/5ouma/bluetti-exporter/internal/bluetti"
	"github.com/5ouma/bluetti-exporter/internal/config"
)

type emptySource struct{}

func (emptySource) ListDevices(context.Context) ([]bluetti.Device, error) {
	return nil, nil
}

func (emptySource) ReportedData(context.Context, string, time.Time, time.Time) ([]bluetti.ReportedData, error) {
	return nil, nil
}

func TestIsHealthcheck(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want bool
	}{
		{name: "healthcheck argument", args: []string{"bluetti-exporter", "healthcheck"}, want: true},
		{name: "different argument", args: []string{"bluetti-exporter", "serve"}},
		{name: "extra argument", args: []string{"bluetti-exporter", "healthcheck", "extra"}},
		{name: "no argument", args: []string{"bluetti-exporter"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isHealthcheck(tt.args); got != tt.want {
				t.Fatalf("isHealthcheck(%v) = %t, want %t", tt.args, got, tt.want)
			}
		})
	}
}

func TestRunWithHealthcheck(t *testing.T) {
	for _, tt := range []struct {
		name   string
		status int
		want   int
	}{
		{name: "ready", status: http.StatusOK},
		{name: "not ready", status: http.StatusServiceUnavailable, want: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
			}))
			defer server.Close()
			t.Setenv("PORT", strconv.Itoa(server.Listener.Addr().(*net.TCPAddr).Port))
			if got := run([]string{"bluetti-exporter", "healthcheck"}, healthcheckURL); got != tt.want {
				t.Fatalf("run() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestRunReturnsConfigurationError(t *testing.T) {
	if os.Getenv("BLUETTI_TEST_MAIN_HELPER") == "1" {
		os.Args = []string{"bluetti-exporter"}
		main()
		return
	}
	t.Setenv("BLUETTI_APP_KEY", "")
	t.Setenv("BLUETTI_APP_SECRET", "")
	if got := run([]string{"bluetti-exporter"}, healthcheckURL); got != 2 {
		t.Fatalf("run() = %d, want 2", got)
	}

	command := exec.Command(os.Args[0], "-test.run=^TestRunReturnsConfigurationError$")
	command.Env = append(os.Environ(), "BLUETTI_TEST_MAIN_HELPER=1", "BLUETTI_APP_KEY=", "BLUETTI_APP_SECRET=")
	if err := command.Run(); err == nil {
		t.Fatal("main() helper exited successfully, want exit code 2")
	}

	t.Setenv("BLUETTI_APP_KEY", "key")
	t.Setenv("BLUETTI_APP_SECRET", "secret")
	t.Setenv("PORT", "99999")
	t.Setenv("POLL_INTERVAL", "1h")
	if got := run([]string{"bluetti-exporter"}, healthcheckURL); got != 2 {
		t.Fatalf("run() = %d, want 2", got)
	}
}

func TestServeStopsOnContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(20*time.Millisecond, cancel)
	defer cancel()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := config.Config{Port: 0, PollInterval: time.Hour}
	if got := serve(ctx, cfg, emptySource{}, logger); got != 0 {
		t.Fatalf("serve() = %d, want 0", got)
	}
}

func TestServeReportsListenError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := config.Config{Port: -1, PollInterval: time.Hour}
	if got := serve(ctx, cfg, emptySource{}, logger); got != 1 {
		t.Fatalf("serve() = %d, want 1", got)
	}
}
