package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sohamD07/task-management-api/internal/models"
)

var ErrTaskNotFound = errors.New("task not found")

type TaskRepository struct {
	pool *pgxpool.Pool
}

func NewTaskRepository(pool *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{
		pool: pool,
	}
}

func (r *TaskRepository) GetAll(ctx context.Context, offset int64, limit int64, completed *bool) ([]models.Task, error) {
	query := `
		SELECT id, title, completed, created_at, updated_at
		FROM tasks
		WHERE ($3::BOOLEAN IS NULL OR completed = $3)
		ORDER BY id
		LIMIT $1
		OFFSET $2;
	`
	rows, err := r.pool.Query(ctx, query, limit, offset, completed)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch tasks: %w", err)
	}
	defer rows.Close()

	tasks := make([]models.Task, 0)

	for rows.Next() {
		var task models.Task
		if err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Completed,
			&task.CreatedAt,
			&task.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan task: %w", err)
		}
		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate task rows: %w", err)
	}
	return tasks, nil
}

func (r *TaskRepository) Create(ctx context.Context, request models.CreateTaskRequest) (models.Task, error) {
	query := `
		INSERT INTO tasks (title, completed)
		VALUES ($1, $2)
		RETURNING id, title, completed, created_at, updated_at;
	`
	var task models.Task
	err := r.pool.QueryRow(ctx, query, request.Title, request.Completed).Scan(
		&task.ID,
		&task.Title,
		&task.Completed,
		&task.CreatedAt,
		&task.UpdatedAt,
	)
	if err != nil {
		return models.Task{}, fmt.Errorf("failed to create task: %w", err)
	}
	return task, nil
}

func (r *TaskRepository) GetByID(ctx context.Context, id int64) (models.Task, error) {
	query := `
		SELECT id, title, completed, created_at, updated_at
		FROM tasks
		WHERE id = $1;
	`
	var task models.Task
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&task.ID,
		&task.Title,
		&task.Completed,
		&task.CreatedAt,
		&task.UpdatedAt,
	)
	if err != nil {
		return models.Task{}, fmt.Errorf("failed to fetch task: %w", err)
	}
	return task, nil
}

func (r *TaskRepository) Update(ctx context.Context, id int64, request models.UpdateTaskRequest) (models.Task, error) {
	query := `
		UPDATE tasks
		SET
			title = COALESCE($1, title),
			completed = COALESCE($2, completed),
			updated_at = NOW()
		WHERE id = $3
		RETURNING id, title, completed, created_at, updated_at;
	`
	var task models.Task
	err := r.pool.QueryRow(ctx, query, request.Title, request.Completed, id).Scan(
		&task.ID,
		&task.Title,
		&task.Completed,
		&task.CreatedAt,
		&task.UpdatedAt,
	)
	if err != nil {
		return models.Task{}, fmt.Errorf("failed to update task: %w", err)
	}
	return task, nil
}

func (r *TaskRepository) Delete(ctx context.Context, id int64) error {
	query := `
		DELETE FROM tasks
		WHERE id = $1;
	`
	commandTag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}
	rowsAffected := commandTag.RowsAffected()
	if rowsAffected == 0 {
		return ErrTaskNotFound
	}
	return nil
}

func (r *TaskRepository) Count(ctx context.Context, completed *bool) (int64, error) {
	query := `
		SELECT COUNT(*) FROM tasks
		WHERE ($1::BOOLEAN IS NULL OR completed = $1);
	`
	var totalTasks int64
	err := r.pool.QueryRow(ctx, query, completed).Scan(
		&totalTasks,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to count tasks: %w", err)
	}
	return totalTasks, nil
}
