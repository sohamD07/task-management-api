package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/sohamD07/task-management-api/internal/models"
	"github.com/sohamD07/task-management-api/internal/repositories"
)

var ErrInvalidTaskTitle = errors.New("title cannot be empty")
var ErrInvalidID = errors.New("Invalid task id")
var ErrTaskNotFound = errors.New("task not found")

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

func (s *TaskService) GetByID(ctx context.Context, id int64) (models.Task, error) {
	if id <= 0 {
		return models.Task{}, ErrInvalidID
	}
	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Task{}, ErrTaskNotFound
		}

		return models.Task{}, err
	}

	return task, nil
}
