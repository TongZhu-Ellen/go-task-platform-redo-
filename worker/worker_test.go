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

const dsn = "postgres://postgres@127.0.0.1:5432/go_task_platform?sslmode=disable" // 暂时用同一个数据库吧。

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
	defer db.Delete(goodJob)

	if err := db.WithContext(ctx).Create(badJob).Error; err != nil {
		t.Fatal(err)
	}
	defer db.Delete(badJob)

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

	// Wait 30 seconds
	time.Sleep(30 * time.Second)
	
	fmt.Printf("================\n")
	fmt.Printf("30s passed! \n")
	fmt.Printf("================\n")
	

	// Results
	var goodResult, badResult api.Job

	if err := db.First(&goodResult, goodJob.ID).Error; err != nil {
		t.Fatal(err)
	}
	if goodResult.State != api.JobCompleted {
		t.Errorf("expected good job state %s, got %s",
			api.JobCompleted, goodResult.State)
	}

	if err := db.First(&badResult, badJob.ID).Error; err != nil {
		t.Fatal(err)
	}
	if badResult.State != api.JobDiscarded {
		t.Errorf("expected bad job state %s, got %s",
			api.JobDiscarded, badResult.State)
	}




	

	
}
