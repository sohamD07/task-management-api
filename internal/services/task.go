package services

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/sohamD07/task-management-api/internal/models"
	"github.com/sohamD07/task-management-api/internal/repositories"
)

var ErrInvalidTaskTitle = errors.New("title cannot be empty")
var ErrInvalidID = errors.New("invalid task id")
var ErrInvalidPage = errors.New("invalid page value")
var ErrInvalidLimit = errors.New("invalid limit value")
var ErrTaskNotFound = errors.New("task not found")
var ErrTaskFieldSupplied = errors.New("at least one field must be supplied")

type TaskService struct {
	repo *repositories.TaskRepository
}

func NewTaskService(repo *repositories.TaskRepository) *TaskService {
	return &TaskService{
		repo: repo,
	}
}

func (s *TaskService) GetTasks(ctx context.Context, page int64, limit int64, completed *bool) ([]models.Task, int64, error) {
	if page <= 0 {
		return nil, 0, ErrInvalidPage
	}
	if limit <= 0 || limit > 100 {
		return nil, 0, ErrInvalidLimit
	}
	if page-1 > math.MaxInt64/limit {
		return nil, 0, ErrInvalidPage
	}

	offset := (page - 1) * limit
	tasks, err := s.repo.GetAll(ctx, offset, limit, completed)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to fetch tasks : %w", err)
	}

	noOfTasks, err := s.repo.Count(ctx, completed)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count tasks : %w", err)
	}

	return tasks, noOfTasks, nil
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

func (s *TaskService) UpdateTask(ctx context.Context, id int64, request models.UpdateTaskRequest) (models.Task, error) {
	if id <= 0 {
		return models.Task{}, ErrInvalidID
	}

	if request.Title == nil && request.Completed == nil {
		return models.Task{}, ErrTaskFieldSupplied
	}

	if request.Title != nil {
		*request.Title = strings.TrimSpace(*request.Title)

		if *request.Title == "" {
			return models.Task{}, ErrInvalidTaskTitle
		}
	}

	task, err := s.repo.Update(ctx, id, request)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Task{}, ErrTaskNotFound
		}

		return models.Task{}, err
	}
	return task, nil
}

func (s *TaskService) DeleteTask(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidID
	}

	err := s.repo.Delete(ctx, id)
	if err != nil {
		if errors.Is(err, repositories.ErrTaskNotFound) {
			return ErrTaskNotFound
		}

		return err
	}
	return nil
}
