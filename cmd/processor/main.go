package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/portfolio/eventflow/internal/broker"
	"github.com/portfolio/eventflow/internal/config"
	"github.com/portfolio/eventflow/internal/platform"
	"github.com/portfolio/eventflow/internal/processor"
	"github.com/portfolio/eventflow/internal/storage"
	"github.com/portfolio/eventflow/internal/telemetry"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	ctx, stop := platform.Context()
	defer stop()
	logger := platform.Logger("processor")
	cfg := config.Load()

	store := connectPostgres(ctx, cfg.PostgresDSN, logger)
	defer store.Close()
	cache := storage.NewCache(cfg.RedisAddr)
	defer cache.Close()
	consumer := broker.NewConsumer(cfg.KafkaBrokers, cfg.KafkaTopic, cfg.KafkaGroup)
	defer consumer.Close()
	metrics := telemetry.NewMetrics("eventflow_processor")
	worker := processor.New(consumer, store, cache, metrics, logger)

	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/health/live", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	server := &http.Server{
		Addr:              cfg.ProcessorAddr,
		Handler:           mux,
		ReadHeaderTimeout: 3 * time.Second,
	}
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()
	workerErrors := make(chan error, 1)
	go func() {
		workerErrors <- worker.Run(ctx)
	}()

	select {
	case <-ctx.Done():
	case err := <-serverErrors:
		if err != nil && err != http.ErrServerClosed {
			logger.Error("metrics server stopped", "error", err)
		}
		stop()
	case err := <-workerErrors:
		if err != nil {
			logger.Error("processor stopped", "error", err)
		}
		stop()
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
}

func connectPostgres(ctx context.Context, dsn string, logger *slog.Logger) *storage.Postgres {
	for {
		store, err := storage.NewPostgres(ctx, dsn)
		if err == nil {
			return store
		}
		if errors.Is(ctx.Err(), context.Canceled) {
			panic(ctx.Err())
		}
		logger.Warn("waiting for postgres", "error", err)
		select {
		case <-ctx.Done():
			panic(ctx.Err())
		case <-time.After(2 * time.Second):
		}
	}
}
