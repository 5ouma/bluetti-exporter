package healthcheck

import (
	"fmt"
	"io"
	"net/http"
)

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
