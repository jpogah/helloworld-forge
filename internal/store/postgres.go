package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/example/helloworld-forge/internal/model"
)

// PostgresStore implements the Store interface using PostgreSQL via pgx.
type PostgresStore struct {
	pool *pgxpool.Pool
}

// NewPostgresStore returns a new PostgresStore backed by the given connection pool.
func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

// wrapNotFound converts pgx.ErrNoRows into a descriptive not-found error.
func wrapNotFound(err error, entity string, id uuid.UUID) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%s not found: %s", entity, id)
	}
	return err
}

// CreateTodo inserts a new todo and populates server-generated fields via RETURNING.
func (s *PostgresStore) CreateTodo(ctx context.Context, todo *model.Todo) error {
	query := `
		INSERT INTO todos (user_id, title, description, status, priority, project_id, due_date)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at`

	return s.pool.QueryRow(ctx, query,
		todo.UserID,
		todo.Title,
		todo.Description,
		todo.Status,
		todo.Priority,
		todo.ProjectID,
		todo.DueDate,
	).Scan(&todo.ID, &todo.CreatedAt, &todo.UpdatedAt)
}

// GetTodo retrieves a single todo by ID. The caller must verify user ownership.
func (s *PostgresStore) GetTodo(ctx context.Context, todoID uuid.UUID) (*model.Todo, error) {
	query := `
		SELECT id, user_id, title, description, status, priority, project_id, due_date, created_at, updated_at
		FROM todos
		WHERE id = $1`

	var todo model.Todo
	err := s.pool.QueryRow(ctx, query, todoID).Scan(
		&todo.ID,
		&todo.UserID,
		&todo.Title,
		&todo.Description,
		&todo.Status,
		&todo.Priority,
		&todo.ProjectID,
		&todo.DueDate,
		&todo.CreatedAt,
		&todo.UpdatedAt,
	)
	if err != nil {
		return nil, wrapNotFound(err, "todo", todoID)
	}
	return &todo, nil
}

// ListTodos returns todos for a user, applying optional filters and pagination.
// Results are ordered by created_at DESC.
func (s *PostgresStore) ListTodos(ctx context.Context, userID uuid.UUID, filters TodoFilters) ([]*model.Todo, error) {
	query := `
		SELECT id, user_id, title, description, status, priority, project_id, due_date, created_at, updated_at
		FROM todos
		WHERE user_id = $1`

	args := []any{userID}
	argIndex := 2

	if filters.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, *filters.Status)
		argIndex++
	}

	if filters.Priority != nil {
		query += fmt.Sprintf(" AND priority = $%d", argIndex)
		args = append(args, *filters.Priority)
		argIndex++
	}

	if filters.ProjectID != nil {
		query += fmt.Sprintf(" AND project_id = $%d", argIndex)
		args = append(args, *filters.ProjectID)
		argIndex++
	}

	query += " ORDER BY created_at DESC"

	if filters.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, filters.Limit)
		argIndex++
	}

	if filters.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIndex)
		args = append(args, filters.Offset)
		argIndex++
	}

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var todos []*model.Todo
	for rows.Next() {
		var todo model.Todo
		if err := rows.Scan(
			&todo.ID,
			&todo.UserID,
			&todo.Title,
			&todo.Description,
			&todo.Status,
			&todo.Priority,
			&todo.ProjectID,
			&todo.DueDate,
			&todo.CreatedAt,
			&todo.UpdatedAt,
		); err != nil {
			return nil, err
		}
		todos = append(todos, &todo)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if todos == nil {
		todos = []*model.Todo{}
	}

	return todos, nil
}

// UpdateTodo applies partial field updates using the COALESCE pattern and returns the updated row.
func (s *PostgresStore) UpdateTodo(ctx context.Context, todoID uuid.UUID, update TodoUpdate) (*model.Todo, error) {
	query := `
		UPDATE todos
		SET title       = COALESCE($1, title),
		    description = COALESCE($2, description),
		    status      = COALESCE($3, status),
		    priority    = COALESCE($4, priority),
		    due_date    = COALESCE($5, due_date),
		    updated_at  = now()
		WHERE id = $6
		RETURNING id, user_id, title, description, status, priority, project_id, due_date, created_at, updated_at`

	var todo model.Todo
	err := s.pool.QueryRow(ctx, query,
		update.Title,
		update.Description,
		update.Status,
		update.Priority,
		update.DueDate,
		todoID,
	).Scan(
		&todo.ID,
		&todo.UserID,
		&todo.Title,
		&todo.Description,
		&todo.Status,
		&todo.Priority,
		&todo.ProjectID,
		&todo.DueDate,
		&todo.CreatedAt,
		&todo.UpdatedAt,
	)
	if err != nil {
		return nil, wrapNotFound(err, "todo", todoID)
	}
	return &todo, nil
}

// DeleteTodo removes a todo by ID.
func (s *PostgresStore) DeleteTodo(ctx context.Context, todoID uuid.UUID) error {
	query := `DELETE FROM todos WHERE id = $1`

	result, err := s.pool.Exec(ctx, query, todoID)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("todo not found: %s", todoID)
	}
	return nil
}
