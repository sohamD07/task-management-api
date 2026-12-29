package models

import "time"

type Task struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type TaskListResponse struct {
	Status string `json:"status"`
	Data   []Task `json:"data"`
}

type CreateTaskRequest struct {
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}
type TaskResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    Task   `json:"data"`
}

type UpdateTaskRequest struct {
	Title     *string `json:"title"`
	Completed *bool   `json:"completed"`
}
