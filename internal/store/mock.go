package store

import (
	"context"
	"fmt"
	"sync"
)

type MockStore struct {
	mu    sync.RWMutex
	todos map[string]Todo
}

func NewMockStore() *MockStore {
	return &MockStore{
		todos: make(map[string]Todo),
	}
}

func (m *MockStore) CreateTodo(ctx context.Context, todo *Todo) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.todos[todo.ID]; exists {
		return fmt.Errorf("todo already exists: %s", todo.ID)
	}

	m.todos[todo.ID] = *todo
	return nil
}

func (m *MockStore) GetTodo(ctx context.Context, id string) (*Todo, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	todo, exists := m.todos[id]
	if !exists {
		return nil, fmt.Errorf("todo not found: %s", id)
	}
	return &todo, nil
}

func (m *MockStore) ListTodos(ctx context.Context, filter ListTodosFilter) ([]Todo, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var filtered []Todo
	for _, todo := range m.todos {
		if todo.UserID != filter.UserID {
			continue
		}
		if filter.Completed != nil && todo.Completed != *filter.Completed {
			continue
		}
		if filter.Priority != nil && todo.Priority != *filter.Priority {
			continue
		}
		filtered = append(filtered, todo)
	}

	// Apply offset
	if filter.Offset > 0 {
		if filter.Offset >= len(filtered) {
			return []Todo{}, nil
		}
		filtered = filtered[filter.Offset:]
	}

	// Apply limit
	if filter.Limit > 0 && filter.Limit < len(filtered) {
		filtered = filtered[:filter.Limit]
	}

	return filtered, nil
}

func (m *MockStore) UpdateTodo(ctx context.Context, todo *Todo) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.todos[todo.ID]; !exists {
		return fmt.Errorf("todo not found: %s", todo.ID)
	}

	m.todos[todo.ID] = *todo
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
