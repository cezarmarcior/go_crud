package domain

import (
	"time"

	"github.com/google/uuid"
)

type Todo struct {
	ID          string    `json:"id" gorm:"type:text;primaryKey"`
	Title       string    `json:"title" gorm:"type:text;not null"`
	Description string    `json:"description" gorm:"type:text"`
	Completed   bool      `json:"completed" gorm:"default:false"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func NewTodo(title, description string) *Todo {
	now := time.Now().UTC()
	return &Todo{
		ID:          uuid.New().String(),
		Title:       title,
		Description: description,
		Completed:   false,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

type CreateTodoInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type UpdateTodoInput struct {
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	Completed   *bool   `json:"completed,omitempty"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
