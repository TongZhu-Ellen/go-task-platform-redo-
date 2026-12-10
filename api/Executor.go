package api

import (
	"context"
	"log"
)

type Executor func(ctx context.Context, j *Job) error

func DemoExecutor(ctx context.Context, j *Job) error {
	log.Printf(
		"[DemoExecutor] JobID=%d Type=%s Attempt=%d Args=%s",
		j.ID,
		j.Type,
		j.Attempt,
		j.Args,
	)

	return nil
}
