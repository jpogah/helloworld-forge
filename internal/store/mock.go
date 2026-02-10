package store

import (
	"context"
	"errors"

	"github.com/jpogah/helloworld-forge/internal/model"
)

type MockStore struct {
	CreateTodoFn func(ctx context.Context, todo *model.Todo) error
	GetTodoFn    func(ctx context.Context, id string) (*model.Todo, error)
	ListTodosFn  func(ctx context.Context, filter ListTodosFilter) (*ListTodosResult, error)
	UpdateTodoFn func(ctx context.Context, todo *model.Todo) error
	DeleteTodoFn func(ctx context.Context, id string) error
}

func NewMockStore() *MockStore {
	return &MockStore{}
}

func (m *MockStore) CreateTodo(ctx context.Context, todo *model.Todo) error {
	if m.CreateTodoFn != nil {
		return m.CreateTodoFn(ctx, todo)
	}
	return nil
}

func (m *MockStore) GetTodo(ctx context.Context, id string) (*model.Todo, error) {
	if m.GetTodoFn != nil {
		return m.GetTodoFn(ctx, id)
	}
	return nil, errors.New("todo not found")
}

func (m *MockStore) ListTodos(ctx context.Context, filter ListTodosFilter) (*ListTodosResult, error) {
	if m.ListTodosFn != nil {
		return m.ListTodosFn(ctx, filter)
	}
	return &ListTodosResult{Todos: []model.Todo{}, Total: 0}, nil
}

func (m *MockStore) UpdateTodo(ctx context.Context, todo *model.Todo) error {
	if m.UpdateTodoFn != nil {
		return m.UpdateTodoFn(ctx, todo)
	}
	return nil
}

func (m *MockStore) DeleteTodo(ctx context.Context, id string) error {
	if m.DeleteTodoFn != nil {
		return m.DeleteTodoFn(ctx, id)
	}
	return nil
}
