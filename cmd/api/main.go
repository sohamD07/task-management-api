package main

import (
	"log"
	"net/http"

	"github.com/sohamD07/task-management-api/internal/handlers"
	"github.com/sohamD07/task-management-api/internal/services"
)

func main() {
	mux := http.NewServeMux()

	taskService := services.NewTaskService()
	taskHandler := handlers.NewTaskHandler(taskService)

	mux.HandleFunc("GET /health", handlers.HealthHandler)
	mux.HandleFunc("GET /api/v1/tasks", taskHandler.GetTasksHandler)

	log.Println("Server starting on :8080")

	err := http.ListenAndServe(":8080", mux)

	if err != nil {
		log.Fatal(err)
	}
}
