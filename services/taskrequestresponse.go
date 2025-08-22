package services

import (
	"task-management/constants"
	"task-management/models"
)

type Task struct {
	ID          uint                  `json:"id"`
	CreatedAt   models.Timestamp      `json:"created_at"`
	UpdatedAt   models.Timestamp      `json:"updated_at"`
	Title       *string               `json:"title" validate:"required"`
	Description *string               `json:"description"`
	DueDate     models.Timestamp      `json:"due_date" validate:"required"`
	Status      *constants.TaskStatus `json:"status" validate:"required"`
}

type TaskListResponse struct {
	Tasks    []Task  `json:"results"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	PageSize int     `json:"page_size"`
	Total    int64   `json:"total"`
}

type TaskListRequest struct {
	Page     int `json:"page,omitempty"`
	PageSize int `json:"page_size,omitempty"`
}

type TaskCreateRequest struct {
	Task
}

type TaskResponse struct {
	Details string `json:"details"`
}

type TaskUpdateRequest struct {
	ID          string                `json:"id"`
	Title       *string               `json:"title"`
	Description *string               `json:"description"`
	DueDate     models.Timestamp      `json:"due_date"`
	Status      *constants.TaskStatus `json:"status" validate:"required"`
}
