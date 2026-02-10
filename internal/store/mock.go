package store

import (
	"context"
	"fmt"
	"sync"

	"github.com/jpogah/helloworld-forge/internal/model"
)

type MockStore struct {
	mu    sync.RWMutex
	todos map[string]model.Todo
}

func NewMockStore() *MockStore {
	return &MockStore{
		todos: make(map[string]model.Todo),
	}
}

func (m *MockStore) CreateTodo(ctx context.Context, todo *model.Todo) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	id := todo.ID.String()
	if _, exists := m.todos[id]; exists {
		return fmt.Errorf("todo already exists: %s", id)
	}

	m.todos[id] = *todo
	return nil
}

func (m *MockStore) GetTodo(ctx context.Context, id string) (*model.Todo, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	todo, exists := m.todos[id]
	if !exists {
		return nil, fmt.Errorf("todo not found: %s", id)
	}
	return &todo, nil
}

func (m *MockStore) ListTodos(ctx context.Context, filter ListTodosFilter) (*ListTodosResult, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var filtered []model.Todo
	for _, todo := range m.todos {
		if todo.UserID.String() != filter.UserID {
			continue
		}
		if filter.Done != nil && todo.Done != *filter.Done {
			continue
		}
		if filter.Priority != nil && todo.Priority != *filter.Priority {
			continue
		}
		filtered = append(filtered, todo)
	}

	total := len(filtered)

	// Apply offset
	if filter.Offset > 0 {
		if filter.Offset >= len(filtered) {
			return &ListTodosResult{Todos: []model.Todo{}, Total: total}, nil
		}
		filtered = filtered[filter.Offset:]
	}

	// Apply limit
	if filter.Limit > 0 && filter.Limit < len(filtered) {
		filtered = filtered[:filter.Limit]
	}

	if filtered == nil {
		filtered = []model.Todo{}
	}

	return &ListTodosResult{Todos: filtered, Total: total}, nil
}

func (m *MockStore) UpdateTodo(ctx context.Context, todo *model.Todo) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	id := todo.ID.String()
	if _, exists := m.todos[id]; !exists {
		return fmt.Errorf("todo not found: %s", id)
	}

	m.todos[id] = *todo
	return nil
}

func (m *MockStore) DeleteTodo(ctx context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.todos[id]; !exists {
		return fmt.Errorf("todo not found: %s", id)
	}

	delete(m.todos, id)
	return nil
}
