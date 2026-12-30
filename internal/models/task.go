package models

import "time"

type Task struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Pagination struct {
	CurrentPage     int64 `json:"current_page"`
	Limit           int64 `json:"limit"`
	TotalRecords    int64 `json:"total_records"`
	TotalPages      int64 `json:"total_pages"`
	HasNextPage     bool  `json:"has_next_page"`
	HasPreviousPage bool  `json:"has_previous_page"`
}

type TaskListResponse struct {
	Status     string     `json:"status"`
	Data       []Task     `json:"data"`
	Pagination Pagination `json:"pagination"`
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
