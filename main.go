package main

import (
	"context"
	"time"
	"log"

	"github.com/gin-gonic/gin"


	"go-task-platform/database"
	"go-task-platform/api"
	"go-task-platform/job"
	"go-task-platform/registry"
	"go-task-platform/worker"
)

const DSN = "postgres://postgres@127.0.0.1:5432/go_task_platform?sslmode=disable"
const RecoveryInterval = 5 * time.Second



func runRecovery(ctx context.Context, repo api.JobRepo) {
	ticker := time.NewTicker(RecoveryInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := repo.RecoverExpiredJobs(ctx); err != nil {
				log.Printf("recovery failed: %v", err)
			}
		}
	}
}


func main() {
	db, sqlDB, err := database.NewPostgres(DSN)
	if err != nil {
		panic(err)
	}
	defer sqlDB.Close()

	
	repo := job.NewRepository(db)
	ctx := context.Background()

	// Worker
	r := registry.NewRegistry()
	demoWorker1 := worker.NewWorker(repo, "demo", r["demo"])
	go demoWorker1.Run(ctx)

	// Recovery
	go runRecovery(ctx, repo)

	// HTTP API
	handler := job.NewHandler(repo)

	router := gin.Default()
	router.POST("/jobs", handler.Create)
	router.GET("/jobs/:id", handler.GetByID)

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}

}
