package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/5ouma/bluetti-exporter/internal/bluetti"
	"github.com/5ouma/bluetti-exporter/internal/config"
	"github.com/5ouma/bluetti-exporter/internal/healthcheck"
	"github.com/5ouma/bluetti-exporter/internal/metrics"
	"github.com/5ouma/bluetti-exporter/internal/server"
)

const (
	bluettiBaseURL   = "https://open.bluetti.com"
	healthcheckURL   = "http://127.0.0.1:9198/healthz"
	requestTimeout   = 15 * time.Second
	shutdownTimeout  = 10 * time.Second
	healthcheckLimit = 2 * time.Second
)

func main() {
	os.Exit(run(os.Args, healthcheckURL))
}

func run(args []string, endpoint string) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if isHealthcheck(args) {
		if port := os.Getenv("PORT"); port != "" {
			var err error
			endpoint, err = healthcheck.EndpointForPort(port)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
		}
		if err := healthcheck.Check(&http.Client{Timeout: healthcheckLimit}, endpoint); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	}

	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	cfg, err := config.Load()
	if err != nil {
		logger.Error("invalid configuration", "error", err)
		return 2
	}

	client := bluetti.NewClient(http.DefaultClient, bluettiBaseURL, cfg.AppKey, cfg.AppSecret, requestTimeout)
	return serve(ctx, cfg, client, logger)
}

func serve(ctx context.Context, cfg config.Config, source metrics.Source, logger *slog.Logger) int {
	collector := metrics.NewCollector(source, cfg.PollInterval, requestTimeout, logger)
	srv := server.New(fmt.Sprintf(":%d", cfg.Port), collector, logger)
	go collector.Run(ctx)
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			logger.Error("server shutdown failed", "error", err)
		}
	}()

	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		logger.Error("server stopped unexpectedly", "error", err)
		return 1
	}
	return 0
}

func isHealthcheck(args []string) bool {
	return len(args) == 2 && args[1] == "healthcheck"
}
