package storage

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/portfolio/eventflow/internal/domain"
)

type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(ctx context.Context, dsn string) (*Postgres, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Postgres{pool: pool}, nil
}

func (p *Postgres) Close() {
	p.pool.Close()
}

func (p *Postgres) Ping(ctx context.Context) error {
	return p.pool.Ping(ctx)
}

func (p *Postgres) SaveEvent(ctx context.Context, event domain.Event) (bool, error) {
	properties, err := json.Marshal(event.Properties)
	if err != nil {
		return false, err
	}
	tag, err := p.pool.Exec(ctx, `
		INSERT INTO events (id, user_id, event_type, source, occurred_at, properties)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (id) DO NOTHING
	`, event.ID, event.UserID, event.Type, event.Source, event.OccurredAt, properties)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

func (p *Postgres) Summary(ctx context.Context, from, to time.Time) (domain.Summary, error) {
	var result domain.Summary
	err := p.pool.QueryRow(ctx, `
		SELECT COUNT(*), COUNT(DISTINCT user_id)
		FROM events
		WHERE occurred_at >= $1 AND occurred_at < $2
	`, from, to).Scan(&result.TotalEvents, &result.UniqueUsers)
	if err != nil {
		return result, err
	}

	typeRows, err := p.pool.Query(ctx, `
		SELECT event_type, COUNT(*)
		FROM events
		WHERE occurred_at >= $1 AND occurred_at < $2
		GROUP BY event_type
		ORDER BY COUNT(*) DESC
		LIMIT 12
	`, from, to)
	if err != nil {
		return result, err
	}
	result.EventTypes, err = pgx.CollectRows(typeRows, func(row pgx.CollectableRow) (domain.TypeCount, error) {
		var item domain.TypeCount
		err := row.Scan(&item.Type, &item.Count)
		return item, err
	})
	if err != nil {
		return result, err
	}

	timeRows, err := p.pool.Query(ctx, `
		SELECT date_trunc('hour', occurred_at) AS bucket, COUNT(*)
		FROM events
		WHERE occurred_at >= $1 AND occurred_at < $2
		GROUP BY bucket
		ORDER BY bucket
	`, from, to)
	if err != nil {
		return result, err
	}
	result.Timeline, err = pgx.CollectRows(timeRows, func(row pgx.CollectableRow) (domain.TimeCount, error) {
		var item domain.TimeCount
		err := row.Scan(&item.Bucket, &item.Count)
		return item, err
	})
	return result, err
}

func (p *Postgres) Recent(ctx context.Context, limit int) ([]domain.Event, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id, user_id, event_type, source, occurred_at, properties
		FROM events
		ORDER BY occurred_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Event, error) {
		var event domain.Event
		var properties []byte
		err := row.Scan(&event.ID, &event.UserID, &event.Type, &event.Source, &event.OccurredAt, &properties)
		if err == nil {
			err = json.Unmarshal(properties, &event.Properties)
		}
		return event, err
	})
}

func IsConnectionError(err error) bool {
	return err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded)
}
