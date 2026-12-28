package services

import (
	"context"
	"fmt"

	"github.com/sohamD07/task-management-api/internal/models"
	"github.com/sohamD07/task-management-api/internal/repositories"
)

type TaskService struct {
	repo *repositories.TaskRepository
}

func NewTaskService(repo *repositories.TaskRepository) *TaskService {
	return &TaskService{
		repo: repo,
	}
}

func (s *TaskService) GetTasks(ctx context.Context) ([]models.Task, error) {
	tasks, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch tasks : %w", err)
	}
	return tasks, nil
}
