package metrics

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/5ouma/bluetti-exporter/internal/bluetti"
)

// Provides the BLUETTI device discovery and telemetry operations used by Collector.
type Source interface {
	// Returns devices currently available to the exporter.
	ListDevices(context.Context) ([]bluetti.Device, error)
	// Returns telemetry reports for a device and time range.
	ReportedData(context.Context, string, time.Time, time.Time) ([]bluetti.ReportedData, error)
}

// Periodically refreshes BLUETTI telemetry and implements prometheus.Collector.
type Collector struct {
	source            Source
	pollInterval      time.Duration
	logger            *slog.Logger
	now               func() time.Time
	mu                sync.RWMutex
	devices           map[string]deviceState
	lastSuccess       time.Time
	lastScrapeSuccess bool
	lastScrapeReports int
	lastScrapeValues  int
}

type deviceState struct {
	device bluetti.Device
	values map[string]float64
}

// Creates a Collector that refreshes source at the configured interval.
func NewCollector(source Source, pollInterval time.Duration, logger *slog.Logger) *Collector {
	return &Collector{source: source, pollInterval: pollInterval, logger: logger, now: time.Now, devices: make(map[string]deviceState)}
}

// Performs an initial refresh and then periodically refreshes telemetry until ctx is canceled.
func (c *Collector) Run(ctx context.Context) {
	c.refresh(ctx)
	poll := time.NewTicker(c.pollInterval)
	defer poll.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-poll.C:
			c.refresh(ctx)
		}
	}
}

func (c *Collector) discover(ctx context.Context) error {
	devices, err := c.source.ListDevices(ctx)
	if err != nil {
		return err
	}
	c.mu.Lock()
	discovered := make(map[string]deviceState, len(devices))
	for _, device := range devices {
		state := c.devices[device.SN]
		state.device = device
		if state.values == nil {
			state.values = make(map[string]float64)
		}
		discovered[device.SN] = state
	}
	c.devices = discovered
	c.mu.Unlock()
	return nil
}

func (c *Collector) refresh(ctx context.Context) {
	hadError := false
	reportCount := 0
	valueCount := 0
	if err := c.discover(ctx); err != nil {
		hadError = true
		c.logger.Error("discover Bluetti devices", "error", err)
	}
	c.mu.RLock()
	serials := make([]string, 0, len(c.devices))
	for serial := range c.devices {
		serials = append(serials, serial)
	}
	c.mu.RUnlock()
	for _, serial := range serials {
		end := c.now()
		begin := end.Add(-5 * time.Minute)
		data, err := c.source.ReportedData(ctx, serial, begin, end)
		if err == nil && c.now().Sub(end) >= 5*time.Minute {
			end = c.now()
			begin = end.Add(-5 * time.Minute)
			data, err = c.source.ReportedData(ctx, serial, begin, end)
		}
		if err != nil {
			hadError = true
			c.logger.Error("collect Bluetti device", "serial_number", serial, "error", err)
			continue
		}
		reportCount += len(data)
		valueCount += c.update(serial, data)
	}
	c.mu.Lock()
	c.lastScrapeSuccess = !hadError
	c.lastScrapeReports = reportCount
	c.lastScrapeValues = valueCount
	if !hadError {
		c.lastSuccess = time.Now()
	}
	c.mu.Unlock()
}

// Returns the time of the latest refresh that completed without API errors.
func (c *Collector) LastSuccess() time.Time {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.lastSuccess
}
