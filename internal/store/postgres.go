package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jpogah/helloworld-forge/internal/model"
)

type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

func wrapNotFound(err error, entity, id string) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%s not found: %s", entity, id)
	}
	return err
}

func (s *PostgresStore) CreateTodo(ctx context.Context, todo *model.Todo) error {
	query := `
		INSERT INTO todos (id, user_id, title, description, done, priority, due_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	_, err := s.pool.Exec(ctx, query,
		todo.ID,
		todo.UserID,
		todo.Title,
		todo.Description,
		todo.Done,
		todo.Priority,
		todo.DueDate,
		todo.CreatedAt,
		todo.UpdatedAt,
	)
	return err
}

func (s *PostgresStore) GetTodo(ctx context.Context, id string) (*model.Todo, error) {
	query := `
		SELECT id, user_id, title, description, done, priority, due_date, created_at, updated_at
		FROM todos
		WHERE id = $1`

	var todo model.Todo
	err := s.pool.QueryRow(ctx, query, id).Scan(
		&todo.ID,
		&todo.UserID,
		&todo.Title,
		&todo.Description,
		&todo.Done,
		&todo.Priority,
		&todo.DueDate,
		&todo.CreatedAt,
		&todo.UpdatedAt,
	)
	if err != nil {
		return nil, wrapNotFound(err, "todo", id)
	}
	return &todo, nil
}

func (s *PostgresStore) ListTodos(ctx context.Context, filter ListTodosFilter) (*ListTodosResult, error) {
	query := `
		SELECT COUNT(*) OVER() AS total_count,
		       id, user_id, title, description, done, priority, due_date, created_at, updated_at
		FROM todos
		WHERE user_id = $1`

	args := []any{filter.UserID}
	argIndex := 2

	if filter.Done != nil {
		query += fmt.Sprintf(" AND done = $%d", argIndex)
		args = append(args, *filter.Done)
		argIndex++
	}

	if filter.Priority != nil {
		query += fmt.Sprintf(" AND priority = $%d", argIndex)
		args = append(args, *filter.Priority)
		argIndex++
	}

	query += " ORDER BY created_at DESC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, filter.Limit)
		argIndex++
	}

	if filter.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIndex)
		args = append(args, filter.Offset)
	}

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var (
		todos []model.Todo
		total int
	)
	for rows.Next() {
		var todo model.Todo
		if err := rows.Scan(
			&total,
			&todo.ID,
			&todo.UserID,
			&todo.Title,
			&todo.Description,
			&todo.Done,
			&todo.Priority,
			&todo.DueDate,
			&todo.CreatedAt,
			&todo.UpdatedAt,
		); err != nil {
			return nil, err
		}
		todos = append(todos, todo)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if todos == nil {
		todos = []model.Todo{}
	}

	return &ListTodosResult{
		Todos: todos,
		Total: total,
	}, nil
}

func (s *PostgresStore) UpdateTodo(ctx context.Context, todo *model.Todo) error {
	query := `
		UPDATE todos
		SET title = $1, description = $2, done = $3, priority = $4, due_date = $5, updated_at = $6
		WHERE id = $7`

	result, err := s.pool.Exec(ctx, query,
		todo.Title,
		todo.Description,
		todo.Done,
		todo.Priority,
		todo.DueDate,
		todo.UpdatedAt,
		todo.ID,
	)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("todo not found: %s", todo.ID)
	}
	return nil
}

func (s *PostgresStore) DeleteTodo(ctx context.Context, id string) error {
	query := `DELETE FROM todos WHERE id = $1`

	result, err := s.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("todo not found: %s", id)
	}
	return nil
}
