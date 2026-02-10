package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

func (s *PostgresStore) CreateTodo(ctx context.Context, todo *Todo) error {
	query := `
		INSERT INTO todos (id, user_id, title, description, completed, priority, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	_, err := s.pool.Exec(ctx, query,
		todo.ID,
		todo.UserID,
		todo.Title,
		todo.Description,
		todo.Completed,
		todo.Priority,
		todo.CreatedAt,
		todo.UpdatedAt,
	)
	return err
}

func (s *PostgresStore) GetTodo(ctx context.Context, id string) (*Todo, error) {
	query := `
		SELECT id, user_id, title, description, completed, priority, created_at, updated_at
		FROM todos
		WHERE id = $1`

	var todo Todo
	err := s.pool.QueryRow(ctx, query, id).Scan(
		&todo.ID,
		&todo.UserID,
		&todo.Title,
		&todo.Description,
		&todo.Completed,
		&todo.Priority,
		&todo.CreatedAt,
		&todo.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("todo not found: %s", id)
		}
		return nil, err
	}
	return &todo, nil
}

func (s *PostgresStore) ListTodos(ctx context.Context, filter ListTodosFilter) ([]Todo, error) {
	query := `
		SELECT id, user_id, title, description, completed, priority, created_at, updated_at
		FROM todos
		WHERE user_id = $1`

	args := []any{filter.UserID}
	argIndex := 2

	if filter.Completed != nil {
		query += fmt.Sprintf(" AND completed = $%d", argIndex)
		args = append(args, *filter.Completed)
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

	var todos []Todo
	for rows.Next() {
		var todo Todo
		if err := rows.Scan(
			&todo.ID,
			&todo.UserID,
			&todo.Title,
			&todo.Description,
			&todo.Completed,
			&todo.Priority,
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

	return todos, nil
}

func (s *PostgresStore) UpdateTodo(ctx context.Context, todo *Todo) error {
	query := `
		UPDATE todos
		SET title = $1, description = $2, completed = $3, priority = $4, updated_at = $5
		WHERE id = $6`

	result, err := s.pool.Exec(ctx, query,
		todo.Title,
		todo.Description,
		todo.Completed,
		todo.Priority,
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
