package store

import "context"

type Todo struct {
	ID        string
	Title     string
	Completed bool
}

type Store interface {
	CreateTodo(ctx context.Context, todo *Todo) error
	GetTodo(ctx context.Context, id string) (*Todo, error)
	ListTodos(ctx context.Context) ([]*Todo, error)
	UpdateTodo(ctx context.Context, todo *Todo) error
	DeleteTodo(ctx context.Context, id string) error
}
