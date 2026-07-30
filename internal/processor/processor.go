package processor

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/portfolio/eventflow/internal/broker"
	"github.com/portfolio/eventflow/internal/storage"
	"github.com/portfolio/eventflow/internal/telemetry"
)

type Processor struct {
	consumer *broker.Consumer
	store    *storage.Postgres
	cache    *storage.Cache
	metrics  *telemetry.Metrics
	logger   *slog.Logger
}

func New(consumer *broker.Consumer, store *storage.Postgres, cache *storage.Cache, metrics *telemetry.Metrics, logger *slog.Logger) *Processor {
	return &Processor{consumer: consumer, store: store, cache: cache, metrics: metrics, logger: logger}
}

func (p *Processor) Run(ctx context.Context) error {
	for {
		message, event, err := p.consumer.Fetch(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return nil
			}
			p.metrics.Failed.Inc()
			p.logger.Error("event fetch failed", "error", err)
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(time.Second):
				continue
			}
		}
		started := time.Now()
		processCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		first, err := p.cache.MarkProcessed(processCtx, event.ID, 7*24*time.Hour)
		if err == nil && !first {
			p.metrics.Duplicates.Inc()
			err = p.consumer.Commit(processCtx, message)
			cancel()
			if err != nil {
				p.logger.Error("duplicate commit failed", "error", err, "event_id", event.ID)
			}
			continue
		}
		inserted, err := p.store.SaveEvent(processCtx, event)
		if err != nil {
			_ = p.cache.Forget(processCtx, event.ID)
			p.metrics.Failed.Inc()
			p.logger.Error("event persistence failed", "error", err, "event_id", event.ID)
			cancel()
			continue
		}
		if !inserted {
			p.metrics.Duplicates.Inc()
		} else {
			p.metrics.Processed.Inc()
		}
		if err := p.consumer.Commit(processCtx, message); err != nil {
			p.metrics.Failed.Inc()
			p.logger.Error("event commit failed", "error", err, "event_id", event.ID)
			cancel()
			continue
		}
		p.metrics.Latency.Observe(time.Since(started).Seconds())
		cancel()
	}
}
