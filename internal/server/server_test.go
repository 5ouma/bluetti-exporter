package server

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/5ouma/bluetti-exporter/internal/bluetti"
	"github.com/5ouma/bluetti-exporter/internal/metrics"
)

type readySource struct{}

func (readySource) ListDevices(context.Context) ([]bluetti.Device, error) {
	return nil, nil
}

func (readySource) ReportedData(context.Context, string, time.Time, time.Time) ([]bluetti.ReportedData, error) {
	return nil, nil
}

func TestHandlers(t *testing.T) {
	collector := metrics.NewCollector(nil, time.Hour, time.Second, slog.New(slog.NewTextHandler(io.Discard, nil)))
	srv := New(":9198", collector, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ts := httptest.NewServer(srv.Handler)
	defer ts.Close()

	tests := []struct {
		path           string
		wantStatus     int
		wantBodyString string
	}{
		{path: "/healthz", wantStatus: http.StatusOK},
		{path: "/readyz", wantStatus: http.StatusServiceUnavailable},
		{
			path: "/metrics", wantStatus: http.StatusOK,
			wantBodyString: "# HELP bluetti_exporter_discovered_devices Number of devices in the latest successful discovery.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			response, err := ts.Client().Get(ts.URL + tt.path)
			if err != nil {
				t.Fatal(err)
			}
			defer closeBody(t, response)
			if response.StatusCode != tt.wantStatus {
				t.Fatalf("status = %d, want %d", response.StatusCode, tt.wantStatus)
			}
			if tt.wantBodyString != "" {
				body, err := io.ReadAll(response.Body)
				if err != nil {
					t.Fatalf("read response body: %v", err)
				}
				if !strings.Contains(string(body), tt.wantBodyString) {
					t.Fatalf("response body does not contain %q: %s", tt.wantBodyString, body)
				}
				if tt.path == "/metrics" && !strings.Contains(string(body), "# TYPE bluetti_exporter_discovered_devices gauge\nbluetti_exporter_discovered_devices 0") {
					t.Fatalf("metrics response is missing Prometheus gauge output: %s", body)
				}
			}
		})
	}

	readyCollector := metrics.NewCollector(readySource{}, time.Hour, time.Second, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ctx, cancel := context.WithCancel(context.Background())
	go readyCollector.Run(ctx)
	defer cancel()
	for readyCollector.LastSuccess().IsZero() {
		time.Sleep(time.Millisecond)
	}
	readyServer := New(":9198", readyCollector, slog.New(slog.NewTextHandler(io.Discard, nil)))
	readyTS := httptest.NewServer(readyServer.Handler)
	defer readyTS.Close()
	response, err := readyTS.Client().Get(readyTS.URL + "/readyz")
	if err != nil {
		t.Fatal(err)
	}
	defer closeBody(t, response)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("ready status = %d, want %d", response.StatusCode, http.StatusOK)
	}
}

func closeBody(t *testing.T, response *http.Response) {
	t.Helper()
	if err := response.Body.Close(); err != nil {
		t.Fatalf("close response body: %v", err)
	}
}
