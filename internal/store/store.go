package store

import (
	"context"

	"github.com/jpogah/helloworld-forge/internal/model"
)

type ListTodosFilter struct {
	UserID   string
	Done     *bool
	Priority *string
	Limit    int
	Offset   int
}

type ListTodosResult struct {
	Todos []model.Todo
	Total int
}

type Store interface {
	CreateTodo(ctx context.Context, todo *model.Todo) error
	GetTodo(ctx context.Context, id string) (*model.Todo, error)
	ListTodos(ctx context.Context, filter ListTodosFilter) (*ListTodosResult, error)
	UpdateTodo(ctx context.Context, todo *model.Todo) error
	DeleteTodo(ctx context.Context, id string) error
}
