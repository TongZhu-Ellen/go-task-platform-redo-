package api

import (
	"encoding/json"
	"time"
)

type Job struct {
	ID        int64           `json:"id"`
	CreatedAt time.Time       `json:"created_at"`
	Type      string          `json:"type"`
	Args      json.RawMessage `json:"args"`

	State       JobState   `json:"state"`
	AvailableAt *time.Time `json:"available_at,omitempty"`

	Attempt     int32      `json:"attempt"`
	LastAttempt *time.Time `json:"last_attempt,omitempty"`
	LastError   *string    `json:"last_error,omitempty"`
}

type JobState string

const (
	JobAvailable JobState = "available"
	JobRunning   JobState = "running"
	JobCompleted JobState = "completed"
	JobDiscarded JobState = "discarded"
)

type JobRequest struct {
    Type        string          `json:"type" binding:"required"`
    Args        json.RawMessage `json:"args"`
    AvailableAt *time.Time      `json:"available_at"`
}
