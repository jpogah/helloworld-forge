package store

import "context"

type MockStore struct {
	CreateTodoFunc func(ctx context.Context, todo *Todo) error
	GetTodoFunc    func(ctx context.Context, id string) (*Todo, error)
	ListTodosFunc  func(ctx context.Context) ([]*Todo, error)
	UpdateTodoFunc func(ctx context.Context, todo *Todo) error
	DeleteTodoFunc func(ctx context.Context, id string) error
}

func (m *MockStore) CreateTodo(ctx context.Context, todo *Todo) error {
	return m.CreateTodoFunc(ctx, todo)
}

func (m *MockStore) GetTodo(ctx context.Context, id string) (*Todo, error) {
	return m.GetTodoFunc(ctx, id)
}

func (m *MockStore) ListTodos(ctx context.Context) ([]*Todo, error) {
	return m.ListTodosFunc(ctx)
}

func (m *MockStore) UpdateTodo(ctx context.Context, todo *Todo) error {
	return m.UpdateTodoFunc(ctx, todo)
}

func (m *MockStore) DeleteTodo(ctx context.Context, id string) error {
	return m.DeleteTodoFunc(ctx, id)
}
