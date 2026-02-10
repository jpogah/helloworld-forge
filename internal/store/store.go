package store

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/example/helloworld-forge/internal/model"
)

// TodoFilters holds optional filtering and pagination parameters for listing todos.
type TodoFilters struct {
	Status    *string    `json:"status,omitempty"`
	Priority  *string    `json:"priority,omitempty"`
	ProjectID *uuid.UUID `json:"project_id,omitempty"`
	Limit     int        `json:"limit,omitempty"`
	Offset    int        `json:"offset,omitempty"`
}

// TodoUpdate holds optional fields for updating a todo.
type TodoUpdate struct {
	Title       *string    `json:"title,omitempty"`
	Description *string    `json:"description,omitempty"`
	Status      *string    `json:"status,omitempty"`
	Priority    *string    `json:"priority,omitempty"`
	DueDate     *time.Time `json:"due_date,omitempty"`
}

// Store defines the interface for data persistence operations.
type Store interface {
	CreateTodo(ctx context.Context, todo *model.Todo) error
	GetTodo(ctx context.Context, todoID uuid.UUID) (*model.Todo, error)
	ListTodos(ctx context.Context, userID uuid.UUID, filters TodoFilters) ([]*model.Todo, error)
	UpdateTodo(ctx context.Context, todoID uuid.UUID, update TodoUpdate) (*model.Todo, error)
	DeleteTodo(ctx context.Context, todoID uuid.UUID) error
}
