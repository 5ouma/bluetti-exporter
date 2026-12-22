package healthcheck

import (
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/5ouma/bluetti-exporter/internal/config"
)

// Validates port and returns the local health endpoint URL.
func EndpointForPort(port string) (string, error) {
	portNumber, err := strconv.Atoi(port)
	if err != nil {
		return "", fmt.Errorf("invalid port %q", port)
	}
	if err := config.ValidatePort(portNumber); err != nil {
		return "", err
	}
	return fmt.Sprintf("http://127.0.0.1:%d/healthz", portNumber), nil
}

// Performs an HTTP health request and reports endpoint or response failures.
func Check(client *http.Client, endpoint string) error {
	response, err := client.Get(endpoint)
	if err != nil {
		return fmt.Errorf("request health endpoint: %w", err)
	}
	_, readErr := io.Copy(io.Discard, response.Body)
	closeErr := response.Body.Close()
	if readErr != nil {
		return fmt.Errorf("read health response: %w", readErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close health response: %w", closeErr)
	}
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("health endpoint returned status %d", response.StatusCode)
	}
	return nil
}
