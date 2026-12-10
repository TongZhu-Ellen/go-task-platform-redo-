package worker

import (
	"context"
	"go-task-platform/api"

	"log"
	"time"
)


const PollInterval = time.Second
const MaxAttempts = 3

type Worker struct {
	jobRepo  api.JobRepo
	jobType  string
	executor api.Executor
}

func NewWorker(
	jobRepo api.JobRepo,
	jobType string,
	executor api.Executor,
) *Worker {

	return &Worker{
		jobRepo:  jobRepo,
		jobType:  jobType,
		executor: executor,
	}
}

func (w *Worker) Run(ctx context.Context) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		j, err := w.jobRepo.Claim(ctx, w.jobType)
		if err != nil {
			log.Printf("worker: failed to claim job: %v", err)
			continue
		}
		if j == nil {
			time.Sleep(PollInterval)
			continue
		}

		err = w.executor(ctx, j)
		var markErr error

		if err != nil {
			log.Printf("worker: job %d execution failed: %v", j.ID, err)

			if j.Attempt < MaxAttempts {
				delay := time.Duration(j.Attempt*j.Attempt*j.Attempt*j.Attempt) * time.Second
				availableAt := time.Now().Add(delay)

				markErr = w.jobRepo.MarkAvail(
					ctx, j.ID, j.Attempt, availableAt, err,
				)

			}

			if j.Attempt >= MaxAttempts {
				markErr = w.jobRepo.MarkDiscarded(ctx, j.ID, j.Attempt, err)

			}

		}

		if err == nil {
			markErr = w.jobRepo.MarkComplete(ctx, j.ID, j.Attempt)
		}

		if markErr != nil {
			log.Printf("worker: failed to update job %d state: %v", j.ID, markErr)
		}

	}
}
