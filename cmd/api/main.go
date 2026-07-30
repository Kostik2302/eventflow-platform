package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/portfolio/eventflow/internal/api"
	"github.com/portfolio/eventflow/internal/broker"
	"github.com/portfolio/eventflow/internal/config"
	"github.com/portfolio/eventflow/internal/platform"
	"github.com/portfolio/eventflow/internal/storage"
	"github.com/portfolio/eventflow/internal/telemetry"
	"github.com/portfolio/eventflow/web"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func main() {
	ctx, stop := platform.Context()
	defer stop()
	logger := platform.Logger("api")
	cfg := config.Load()

	store := connectPostgres(ctx, cfg.PostgresDSN, logger)
	defer store.Close()
	cache := storage.NewCache(cfg.RedisAddr)
	defer cache.Close()
	publisher := broker.NewPublisher(cfg.KafkaBrokers, cfg.KafkaTopic)
	defer publisher.Close()

	traceCtx, traceCancel := context.WithTimeout(ctx, 5*time.Second)
	shutdownTracing, err := telemetry.InitTracing(traceCtx, cfg.OTLPEndpoint, "eventflow-api")
	traceCancel()
	if err == nil {
		defer shutdownTracing(context.Background())
	} else {
		logger.Warn("tracing unavailable", "error", err)
	}

	metrics := telemetry.NewMetrics("eventflow_api")
	handler := api.NewHandler(publisher, store, cache, metrics, logger)
	app := handler.Routes(web.Handler())
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.Handle("/", otelhttp.NewHandler(app, "http.request"))

	server := &http.Server{
		Addr:              cfg.APIAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
	if err := platform.Serve(ctx, server, logger); err != nil {
		logger.Error("server stopped", "error", err)
	}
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
