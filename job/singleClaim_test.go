package job

import (
	"context"
	"testing"
	"time"

	"go-task-platform/database"
	"go-task-platform/api"
)

/*
Channel Broadcast:

<-start:
无缓冲 channel 当前没有数据，goroutine 阻塞在这里。

close(start):
关闭 channel，停止阻塞！

注意：不是接收到了数据，而因为 channel 已关闭，接收操作不再阻塞。

*/





const dsn = "postgres://postgres@127.0.0.1:5432/go_task_platform?sslmode=disable" // 暂时用同一个数据库吧。

func TestClaimConcurrent(t *testing.T) {

	const workers = 20

	ctx := context.Background()

	db, sqlDB, err := database.NewPostgres(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()

	repo := NewRepository(db)

	/* 手动构造 */
	now := time.Now()
	testJob := &api.Job{
		Type:        "test",
		State:       api.JobAvailable,
		AvailableAt: &now,
	}

	if err := repo.create(ctx, testJob); err != nil {
		t.Fatal(err)
	}
	defer db.WithContext(ctx).Delete(testJob)

	type claimResult struct {
		job *Job
		err error
	}

	start := make(chan struct{})
	results := make(chan claimResult, workers)

	/* Fan-out */
	for i := 0; i < workers; i++ {
		go func() {
			<-start

			claimed, err := repo.Claim(ctx, "test")
			results <- claimResult{
				job: claimed,
				err: err,
			}
		}()
	}

	/* Broadcast */
	close(start)

	/* Fan-in */
	var successCount int

	for i := 0; i < workers; i++ {
		result := <-results

		if result.err != nil {
			t.Fatal(result.err)
		}

		if result.job == nil {
			continue
		}

		if result.job.Attempt != 1 {
			t.Errorf("expected Attempt 1, got %d", result.job.Attempt)
		}

		successCount++

	}

	if successCount != 1 {
		t.Fatalf("expected 1 successful claim, got %d", successCount)
	}
}
