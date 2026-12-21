package healthcheck

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

type healthErrorBody struct {
	closeErr error
	readErr  bool
}

func TestEndpointForPort(t *testing.T) {
	for _, tt := range []struct {
		port    string
		want    string
		wantErr bool
	}{
		{port: "9198", want: "http://127.0.0.1:9198/healthz"},
		{port: "9999", want: "http://127.0.0.1:9999/healthz"},
		{port: "invalid", wantErr: true},
		{port: "65536", wantErr: true},
	} {
		got, err := EndpointForPort(tt.port)
		if (err != nil) != tt.wantErr {
			t.Errorf("EndpointForPort(%q) error = %v, wantErr %t", tt.port, err, tt.wantErr)
		}
		if !tt.wantErr && got != tt.want {
			t.Errorf("EndpointForPort(%q) = %q, want %q", tt.port, got, tt.want)
		}
	}
}

func (b *healthErrorBody) Read([]byte) (int, error) {
	if b.readErr {
		return 0, errors.New("read failed")
	}
	return 0, io.EOF
}

func (b *healthErrorBody) Close() error {
	return b.closeErr
}

func TestCheck(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       string
		requestErr bool
		readErr    bool
		closeErr   bool
		wantErr    string
	}{
		{name: "healthy", statusCode: http.StatusOK, body: "ok"},
		{name: "unhealthy", statusCode: http.StatusServiceUnavailable, body: "not ready", wantErr: "status 503"},
		{name: "request error", requestErr: true, wantErr: "request health endpoint"},
		{name: "read error", readErr: true, wantErr: "read health response"},
		{name: "close error", closeErr: true, wantErr: "close health response"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.readErr || tt.closeErr {
				client := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
					body := &healthErrorBody{}
					body.readErr = tt.readErr
					if tt.closeErr {
						body.closeErr = errors.New("close failed")
					}
					return &http.Response{StatusCode: http.StatusOK, Body: body}, nil
				})}
				err := Check(client, "http://example.com/healthz")
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("Check() error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.statusCode)
				_, err := w.Write([]byte(tt.body))
				if err != nil {
					t.Fatalf("write response: %v", err)
				}
			}))
			defer server.Close()
			if tt.requestErr {
				server.Close()
			}
			err := Check(server.Client(), server.URL)
			if tt.wantErr == "" && err != nil {
				t.Fatalf("Check() error = %v", err)
			}
			if tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
				t.Fatalf("Check() error = %v, want %q", err, tt.wantErr)
			}
		})
	}
}
