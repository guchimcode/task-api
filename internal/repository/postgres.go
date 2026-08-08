package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresRepository implements Repository using a pgx connection pool.
// It satisfies the Repository interface — the service never knows
// it's talking to Postgres specifically.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgres creates a PostgresRepository and verifies the connection.
// Fails fast with a clear error if the database is unreachable.
// Tuning MaxConns and MinConns here keeps the pool from overwhelming Postgres.
func NewPostgres(ctx context.Context, databaseURL string) (*PostgresRepository, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("repository.NewPostgres: parse config: %w", err)
	}

	// MaxConns: total connections this pool can open simultaneously
	// MinConns: connections kept warm and ready even when idle
	cfg.MaxConns = 25
	cfg.MinConns = 5

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("repository.NewPostgres: create pool: %w", err)
	}

	// verify connectivity before returning — fail fast
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("repository.NewPostgres: ping: %w", err)
	}

	return &PostgresRepository{pool: pool}, nil
}

// Close releases all connections back to the OS.
// Always call this on shutdown — deferred in main.go.
func (r *PostgresRepository) Close() {
	r.pool.Close()
}

// Pool exposes the underlying pool for health checks.
// The health checker pings the pool on every /ready request.
func (r *PostgresRepository) Pool() *pgxpool.Pool {
	return r.pool
}

// Create inserts a new task and returns the full row including DB-assigned fields.
// RETURNING id, title, done, created_at fetches the auto-generated values
// without a second round-trip to the database.
func (r *PostgresRepository) Create(ctx context.Context, task Task) (Task, error) {
	const q = `
        INSERT INTO tasks (title, done)
        VALUES ($1, $2)
        RETURNING id, title, done, created_at`

	rows, err := r.pool.Query(ctx, q, task.Title, task.Done)
	if err != nil {
		return Task{}, fmt.Errorf("repository.Create: %w", err)
	}

	// CollectOneRow scans exactly one row into a Task using the db struct tags
	created, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[Task])
	if err != nil {
		return Task{}, fmt.Errorf("repository.Create: scan: %w", err)
	}
	return created, nil
}

// GetByID fetches one task by its primary key.
// Returns a wrapped error when the ID doesn't exist — the handler maps this to 404.
func (r *PostgresRepository) GetByID(ctx context.Context, id string) (Task, error) {
	const q = `
        SELECT id, title, done, created_at
        FROM tasks
        WHERE id = $1`

	rows, err := r.pool.Query(ctx, q, id)
	if err != nil {
		return Task{}, fmt.Errorf("repository.GetByID: %w", err)
	}

	task, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[Task])
	if err != nil {
		// pgx.ErrNoRows means the ID didn't match any row
		if err == pgx.ErrNoRows {
			return Task{}, fmt.Errorf("task %s not found", id)
		}
		return Task{}, fmt.Errorf("repository.GetByID: scan: %w", err)
	}
	return task, nil
}

// List returns all tasks ordered by creation time, newest first.
// Returns an empty slice (never nil) so the JSON response is [] not null.
func (r *PostgresRepository) List(ctx context.Context) ([]Task, error) {
	const q = `
        SELECT id, title, done, created_at
        FROM tasks
        ORDER BY created_at DESC`

	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("repository.List: %w", err)
	}

	tasks, err := pgx.CollectRows(rows, pgx.RowToStructByName[Task])
	if err != nil {
		return nil, fmt.Errorf("repository.List: scan: %w", err)
	}

	// pgx.CollectRows returns nil when there are no rows
	// nil encodes as JSON null — clients expect []
	if tasks == nil {
		tasks = []Task{}
	}
	return tasks, nil
}

// Delete removes a task by ID.
// RowsAffected() == 0 means the ID didn't exist — returned as a named error.
// The handler maps this to 404.
func (r *PostgresRepository) Delete(ctx context.Context, id string) error {
	const q = `DELETE FROM tasks WHERE id = $1`

	tag, err := r.pool.Exec(ctx, q, id)
	if err != nil {
		return fmt.Errorf("repository.Delete: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("task %s not found", id)
	}
	return nil
}
