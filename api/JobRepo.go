package api

import (
	"context"
	"time"
)

type JobRepo interface {
	Claim(ctx context.Context, jobType string) (*Job, error)
	MarkComplete(ctx context.Context, id int64, attempt int32) error
	MarkDiscarded(ctx context.Context, id int64, attempt int32, err error) error
	MarkAvail(ctx context.Context, id int64, attempt int32, availableAt time.Time, err error) error
	RecoverExpiredJobs(ctx context.Context) error
}
