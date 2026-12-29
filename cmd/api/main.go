package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/joho/godotenv"
	"github.com/sohamD07/task-management-api/internal/database"
	"github.com/sohamD07/task-management-api/internal/handlers"
	"github.com/sohamD07/task-management-api/internal/repositories"
	"github.com/sohamD07/task-management-api/internal/services"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found; using environment variables")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := database.NewPostgresPool(ctx)

	if err != nil {
		log.Fatalf("Database initialization failed : %v", err)
	}

	defer pool.Close()

	log.Println("Successfully connected to PostgreSQL")

	mux := http.NewServeMux()

	taskRepository := repositories.NewTaskRepository(pool)
	taskService := services.NewTaskService(taskRepository)
	taskHandler := handlers.NewTaskHandler(taskService)

	mux.HandleFunc("GET /health", handlers.HealthHandler)
	mux.HandleFunc("GET /api/v1/tasks", taskHandler.GetTasks)
	mux.HandleFunc("POST /api/v1/tasks", taskHandler.CreateTask)
	mux.HandleFunc("GET /api/v1/tasks/{id}", taskHandler.GetByID)
	mux.HandleFunc("PATCH /api/v1/tasks/{id}", taskHandler.UpdateTask)
	mux.HandleFunc("DELETE /api/v1/tasks/{id}", taskHandler.DeleteTask)

	log.Println("Server starting on :8080")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Printf("HTTP server failed: %v", err)
		return
	}
}
