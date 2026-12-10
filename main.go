package main

import (
	"context"
	"go-task-platform/database"
	"go-task-platform/job"
	"go-task-platform/registry"
	"go-task-platform/worker"
)

const DSN = "postgres://postgres@127.0.0.1:5432/go_task_platform?sslmode=disable"

func main() {
	db, sqlDB, err := database.NewPostgres(DSN)
	if err != nil {
		panic(err)
	}
	defer sqlDB.Close()

	repo := job.NewRepository(db)

	r := registry.NewRegistry()

	demoWorker1 := worker.NewWorker(repo, "demo", r["demo"])
	go demoWorker1.Run(context.Background())

}
