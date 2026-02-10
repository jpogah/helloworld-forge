package model

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type Todo struct {
	ID          uuid.UUID  `json:"id"          db:"id"`
	UserID      uuid.UUID  `json:"user_id"     db:"user_id"`
	Title       string     `json:"title"       db:"title"`
	Description string     `json:"description" db:"description"`
	Done        bool       `json:"done"        db:"done"`
	Priority    string     `json:"priority"    db:"priority"`
	DueDate     *time.Time `json:"due_date"    db:"due_date"`
	CreatedAt   time.Time  `json:"created_at"  db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"  db:"updated_at"`
}

func (t Todo) Validate() error {
	if len(t.Title) == 0 {
		return errors.New("title is required")
	}
	if len(t.Title) > 500 {
		return errors.New("title must not exceed 500 characters")
	}
	return nil
}
