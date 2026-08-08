package repository

import (
	"context"
	"time"
)

// Task is the raw storage model.
// The `db` tags tell pgx.RowToStructByName which column maps to which field.
// Column name "created_at" → field CreatedAt, etc.
type Task struct {
	ID        string    `db:"id"`
	Title     string    `db:"title"`
	Done      bool      `db:"done"`
	CreatedAt time.Time `db:"created_at"`
}

// Repository is unchanged — the interface is still the same four methods.
// Adding Postgres doesn't change the contract at all.
type Repository interface {
	Create(ctx context.Context, task Task) (Task, error)
	GetByID(ctx context.Context, id string) (Task, error)
	List(ctx context.Context) ([]Task, error)
	Delete(ctx context.Context, id string) error
}
