package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/sohamD07/task-management-api/internal/models"
	"github.com/sohamD07/task-management-api/internal/repositories"
)

var ErrInvalidTaskTitle = errors.New("title cannot be empty")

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

func (s *TaskService) CreateTask(ctx context.Context, request models.CreateTaskRequest) (models.Task, error) {
	request.Title = strings.TrimSpace(request.Title)
	if request.Title == "" {
		return models.Task{}, ErrInvalidTaskTitle
	}
	return s.repo.Create(ctx, request)
}
