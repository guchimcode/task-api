package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

// Store is the contract — anything that can create and list tasks
type Store interface {
	Create(ctx context.Context, title string) (Task, error)
	List(ctx context.Context) ([]Task, error)
}

// ── Postgres ──────────────────────────────────────────

type Postgres struct{ pool *pgxpool.Pool }

func NewPostgres(pool *pgxpool.Pool) *Postgres {
	return &Postgres{pool: pool}
}

func (p *Postgres) Create(ctx context.Context, title string) (Task, error) {
	var t Task
	err := p.pool.QueryRow(ctx,
		"INSERT INTO tasks (title) VALUES ($1) RETURNING id, title", title,
	).Scan(&t.ID, &t.Title)
	if err != nil {
		return Task{}, fmt.Errorf("store.Create: %w", err)
	}
	return t, nil
}

func (p *Postgres) List(ctx context.Context) ([]Task, error) {
	rows, err := p.pool.Query(ctx, "SELECT id, title FROM tasks ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("store.List: %w", err)
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Title); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	if tasks == nil {
		tasks = []Task{}
	}
	return tasks, nil
}

// ── Redis cache wrapper ───────────────────────────────
// Wraps any Store and adds caching in front of List.
// Create writes through to the underlying store and invalidates the cache.
// This is the cache-aside pattern.

const listCacheKey = "tasks:list"
const listCacheTTL = 30 * time.Second

type Cached struct {
	store  Store
	client *redis.Client
}

// NewCached wraps an existing Store with a Redis cache layer.
// The caller still sees the same Store interface — nothing else changes.
func NewCached(s Store, client *redis.Client) *Cached {
	return &Cached{store: s, client: client}
}

func (c *Cached) Create(ctx context.Context, title string) (Task, error) {
	task, err := c.store.Create(ctx, title)
	if err != nil {
		return Task{}, err
	}
	// invalidate — list cache is now stale
	c.client.Del(ctx, listCacheKey)
	return task, nil
}

func (c *Cached) List(ctx context.Context) ([]Task, error) {
	// check cache first
	data, err := c.client.Get(ctx, listCacheKey).Bytes()
	if err == nil {
		// cache hit — decode and return immediately
		var tasks []Task
		if err := json.Unmarshal(data, &tasks); err == nil {
			return tasks, nil
		}
	}

	// cache miss — go to Postgres
	tasks, err := c.store.List(ctx)
	if err != nil {
		return nil, err
	}

	// populate cache for next time
	if data, err := json.Marshal(tasks); err == nil {
		c.client.Set(ctx, listCacheKey, data, listCacheTTL)
	}

	return tasks, nil
}
