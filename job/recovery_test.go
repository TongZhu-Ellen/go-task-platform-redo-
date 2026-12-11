package job

import (
	"context"
	"testing"
	"time"

	"go-task-platform/api"
	"go-task-platform/database"
)

func TestRecoveryDiscarded(t *testing.T) {
	db, sqlDB, err := database.NewPostgres(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()

	repo := NewRepository(db)
	ctx := context.Background()

	lastAttempt := time.Now().Add(-2 * JobTimeout)
	availableAt := time.Now().Add(-2 * JobTimeout)

	j := &Job{
		Type:        "test",
		State:       api.JobRunning,
		AvailableAt: &availableAt,
		Attempt:     MaxAttempts,
		LastAttempt: &lastAttempt,
	}

	if err := repo.create(ctx, j); err != nil {
		t.Fatal(err)
	}
	defer db.WithContext(ctx).Delete(j)

	if err := repo.RecoverExpiredJobs(ctx); err != nil {
		t.Fatalf("recover expired jobs: %v", err)
	}

	got, err := repo.getByID(ctx, j.ID)
	if err != nil || got == nil {
		t.Fatal(err)
	}

	if got.State != api.JobDiscarded {
		t.Errorf("expected state %q, got %q", api.JobDiscarded, got.State)
	}

	if got.AvailableAt != nil {
		t.Errorf("expected available_at to be nil, got %v", got.AvailableAt)
	}
}

func TestRecoveryAvailable(t *testing.T) {
	db, sqlDB, err := database.NewPostgres(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()

	repo := NewRepository(db)
	ctx := context.Background()

	lastAttempt := time.Now().Add(-2 * JobTimeout)
	availableAt := time.Now().Add(-2 * JobTimeout)

	j := &Job{
		Type:        "test",
		State:       api.JobRunning,
		AvailableAt: &availableAt,
		Attempt:     MaxAttempts - 1,
		LastAttempt: &lastAttempt,
	}

	if err := repo.create(ctx, j); err != nil {
		t.Fatal(err)
	}
	defer db.WithContext(ctx).Delete(j)

	if err := repo.RecoverExpiredJobs(ctx); err != nil {
		t.Fatalf("recover expired jobs: %v", err)
	}

	got, err := repo.getByID(ctx, j.ID)
	if err != nil || got == nil {
		t.Fatal(err)
	}

	if got.State != api.JobAvailable {
		t.Errorf("expected state %q, got %q", api.JobAvailable, got.State)
	}

	if got.AvailableAt == nil {
		t.Fatal("expected available_at to be set, got nil")
	}

	if got.AvailableAt.Before(lastAttempt) {
		t.Errorf("expected available_at to be updated, got %v", got.AvailableAt)
	}
}