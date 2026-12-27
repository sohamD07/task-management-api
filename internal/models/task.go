package models

type Task struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

type TaskListResponse struct {
	Status string `json:"status"`
	Data   []Task `json:"data"`
}
