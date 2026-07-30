package domain

import (
	"errors"
	"strings"
	"time"
)

type Event struct {
	ID         string         `json:"id"`
	UserID     string         `json:"user_id"`
	Type       string         `json:"type"`
	Source     string         `json:"source"`
	OccurredAt time.Time      `json:"occurred_at"`
	Properties map[string]any `json:"properties"`
}

type EventInput struct {
	ID         string         `json:"id"`
	UserID     string         `json:"user_id"`
	Type       string         `json:"type"`
	Source     string         `json:"source"`
	OccurredAt time.Time      `json:"occurred_at"`
	Properties map[string]any `json:"properties"`
}

func (e EventInput) Validate() error {
	if strings.TrimSpace(e.UserID) == "" {
		return errors.New("user_id is required")
	}
	if strings.TrimSpace(e.Type) == "" {
		return errors.New("type is required")
	}
	if len(e.Type) > 80 {
		return errors.New("type must be at most 80 characters")
	}
	if len(e.Source) > 80 {
		return errors.New("source must be at most 80 characters")
	}
	return nil
}

type Summary struct {
	TotalEvents int64       `json:"total_events"`
	UniqueUsers int64       `json:"unique_users"`
	EventTypes  []TypeCount `json:"event_types"`
	Timeline    []TimeCount `json:"timeline"`
}

type TypeCount struct {
	Type  string `json:"type"`
	Count int64  `json:"count"`
}

type TimeCount struct {
	Bucket time.Time `json:"bucket"`
	Count  int64     `json:"count"`
}
