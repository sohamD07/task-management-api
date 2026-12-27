package services

import (
	"github.com/sohamD07/task-management-api/internal/models"
)

type TaskService struct {
}

func NewTaskService() *TaskService {
	return &TaskService{}
}

func (s *TaskService) GetTasks() []models.Task {
	return []models.Task{
		{
			ID:        1,
			Title:     "Learn Go",
			Completed: false,
		},
		{
			ID:        2,
			Title:     "Build Task API",
			Completed: true,
		},
	}
}
