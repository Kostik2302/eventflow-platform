package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/portfolio/eventflow/internal/broker"
	"github.com/portfolio/eventflow/internal/domain"
	"github.com/portfolio/eventflow/internal/storage"
	"github.com/portfolio/eventflow/internal/telemetry"
)

type Handler struct {
	publisher *broker.Publisher
	store     *storage.Postgres
	cache     *storage.Cache
	metrics   *telemetry.Metrics
	logger    *slog.Logger
}

func NewHandler(publisher *broker.Publisher, store *storage.Postgres, cache *storage.Cache, metrics *telemetry.Metrics, logger *slog.Logger) *Handler {
	return &Handler{publisher: publisher, store: store, cache: cache, metrics: metrics, logger: logger}
}

func (h *Handler) Routes(dashboard http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/events", h.ingest)
	mux.HandleFunc("GET /api/v1/analytics/summary", h.summary)
	mux.HandleFunc("GET /api/v1/events/recent", h.recent)
	mux.HandleFunc("GET /health/live", h.live)
	mux.HandleFunc("GET /health/ready", h.ready)
	mux.Handle("/", dashboard)
	return requestLog(mux, h.logger)
}

func (h *Handler) ingest(w http.ResponseWriter, r *http.Request) {
	var input domain.EventInput
	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		h.metrics.Rejected.Inc()
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	if err := input.Validate(); err != nil {
		h.metrics.Rejected.Inc()
		writeError(w, http.StatusUnprocessableEntity, "validation_error", err.Error())
		return
	}
	id := input.ID
	if id == "" {
		var err error
		id, err = newID()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "id_generation_failed", "could not generate event id")
			return
		}
	}
	occurredAt := input.OccurredAt
	if occurredAt.IsZero() {
		occurredAt = time.Now().UTC()
	}
	event := domain.Event{
		ID:         id,
		UserID:     strings.TrimSpace(input.UserID),
		Type:       strings.TrimSpace(input.Type),
		Source:     strings.TrimSpace(input.Source),
		OccurredAt: occurredAt.UTC(),
		Properties: input.Properties,
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := h.publisher.Publish(ctx, event); err != nil {
		h.metrics.Failed.Inc()
		h.logger.Error("event publish failed", "error", err, "event_id", event.ID)
		writeError(w, http.StatusServiceUnavailable, "broker_unavailable", "event broker is unavailable")
		return
	}
	h.metrics.Accepted.Inc()
	writeJSON(w, http.StatusAccepted, map[string]any{"status": "accepted", "event": event})
}

func (h *Handler) summary(w http.ResponseWriter, r *http.Request) {
	to := time.Now().UTC()
	from := to.Add(-24 * time.Hour)
	if value := r.URL.Query().Get("from"); value != "" {
		parsed, err := time.Parse(time.RFC3339, value)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_from", "from must use RFC3339")
			return
		}
		from = parsed
	}
	if value := r.URL.Query().Get("to"); value != "" {
		parsed, err := time.Parse(time.RFC3339, value)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_to", "to must use RFC3339")
			return
		}
		to = parsed
	}
	if !from.Before(to) {
		writeError(w, http.StatusBadRequest, "invalid_range", "from must be earlier than to")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	result, err := h.store.Summary(ctx, from, to)
	if err != nil {
		h.logger.Error("summary query failed", "error", err)
		writeError(w, http.StatusInternalServerError, "query_failed", "could not load analytics")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) recent(w http.ResponseWriter, r *http.Request) {
	limit := 20
	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 || parsed > 100 {
			writeError(w, http.StatusBadRequest, "invalid_limit", "limit must be between 1 and 100")
			return
		}
		limit = parsed
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	events, err := h.store.Recent(ctx, limit)
	if err != nil {
		h.logger.Error("recent events query failed", "error", err)
		writeError(w, http.StatusInternalServerError, "query_failed", "could not load events")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": events})
}

func (h *Handler) live(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	errs := make([]string, 0, 2)
	if err := h.store.Ping(ctx); err != nil {
		errs = append(errs, "postgres")
	}
	if err := h.cache.Ping(ctx); err != nil {
		errs = append(errs, "redis")
	}
	if len(errs) > 0 {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "not_ready", "unavailable": errs})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func newID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	value[6] = (value[6] & 0x0f) | 0x40
	value[8] = (value[8] & 0x3f) | 0x80
	raw := hex.EncodeToString(value[:])
	return raw[0:8] + "-" + raw[8:12] + "-" + raw[12:16] + "-" + raw[16:20] + "-" + raw[20:32], nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

func requestLog(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		if !errors.Is(r.Context().Err(), context.Canceled) {
			logger.Info("request", "method", r.Method, "path", r.URL.Path, "duration_ms", time.Since(started).Milliseconds())
		}
	})
}
