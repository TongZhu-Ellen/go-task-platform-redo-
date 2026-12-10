
package worker

import (
	"context"
	"fmt"
	"testing"
	"time"

	"go-task-platform/api"
	"go-task-platform/database"
	"go-task-platform/job"
)

const dsn = "postgres://postgres@127.0.0.1:5432/go_task_platform?sslmode=disable"

func TestWorker(t *testing.T) {
	// Setup
	db, sqlDB, err := database.NewPostgres(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()

	repo := job.NewRepository(db)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Fixtures
	now := time.Now()

	goodJob := &api.Job{
		Type:        "good",
		State:       api.JobAvailable,
		AvailableAt: &now,
	}

	badJob := &api.Job{
		Type:        "bad",
		State:       api.JobAvailable,
		AvailableAt: &now,
	}

	// Create test jobs
	if err := db.WithContext(ctx).Create(goodJob).Error; err != nil {
		t.Fatal(err)
	}
	defer db.WithContext(context.Background()).Delete(goodJob)

	if err := db.WithContext(ctx).Create(badJob).Error; err != nil {
		t.Fatal(err)
	}
	defer db.WithContext(context.Background()).Delete(badJob)

	// Executors
	badExecutor := func(ctx context.Context, j *api.Job) error {
		return fmt.Errorf("job %d failed as expected", j.ID)
	}

	// Workers
	goodWorker := NewWorker(repo, "good", api.DemoExecutor)
	badWorker := NewWorker(repo, "bad", badExecutor)

	// Run
	go goodWorker.Run(ctx)
	go badWorker.Run(ctx)

	// Wait 90 seconds
	time.Sleep(120 * time.Second)

	// Stop workers
	fmt.Printf("================\n")
	fmt.Printf("worker stops here. Now let's see the results! \n")
	fmt.Printf("================\n")
	cancel()

	// Results
	var goodResult, badResult api.Job

	if err := db.WithContext(context.Background()).First(&goodResult, goodJob.ID).Error; err != nil {
		t.Fatal(err)
	}

	if err := db.WithContext(context.Background()).First(&badResult, badJob.ID).Error; err != nil {
		t.Fatal(err)
	}

	// Print
	fmt.Printf("Good Job: ID=%d Type=%s State=%s\n",
		goodResult.ID, goodResult.Type, goodResult.State)

	fmt.Printf("Bad Job: ID=%d Type=%s State=%s\n",
		badResult.ID, badResult.Type, badResult.State)

	// Assertions
	if goodResult.State != api.JobCompleted {
		t.Errorf("expected good job state %s, got %s",
			api.JobCompleted, goodResult.State)
	}

	if badResult.State != api.JobDiscarded {
		t.Errorf("expected bad job state %s, got %s",
			api.JobDiscarded, badResult.State)
	}
}
