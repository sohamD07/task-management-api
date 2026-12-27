package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/sohamD07/task-management-api/internal/models"
	"github.com/sohamD07/task-management-api/internal/services"
)

type TaskHandler struct {
	taskService *services.TaskService
}

func NewTaskHandler(taskService *services.TaskService) *TaskHandler {
	return &TaskHandler{
		taskService: taskService,
	}
}

func (s *TaskHandler) GetTasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks := s.taskService.GetTasks()
	response := models.TaskListResponse{
		Status: "success",
		Data:   tasks,
	}

	data, err := json.Marshal(response)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
