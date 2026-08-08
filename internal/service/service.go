package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/guchimcode/task-api/internal/repository"
)

// Task is the service-layer model.
// Deliberately separate from the repository model — they can evolve independently.
type Task struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

// TaskService contains all business logic for tasks.
type TaskService struct {
	repo repository.Repository
}

// New creates a TaskService with the given repository.
func New(repo repository.Repository) *TaskService {
	return &TaskService{repo: repo}
}

func (s *TaskService) Create(ctx context.Context, title string) (Task, error) {
	repoTask, err := s.repo.Create(ctx, repository.Task{
		Title: title,
	})
	if err != nil {
		return Task{}, fmt.Errorf("service.Create: %w", err)
	}
	return toServiceTask(repoTask), nil
}

func (s *TaskService) GetByID(ctx context.Context, id string) (Task, error) {
	repoTask, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return Task{}, fmt.Errorf("service.GetByID: %w", err)
	}
	return toServiceTask(repoTask), nil
}

func (s *TaskService) List(ctx context.Context) ([]Task, error) {
	repoTasks, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("service.List: %w", err)
	}
	tasks := make([]Task, len(repoTasks))
	for i, t := range repoTasks {
		tasks[i] = toServiceTask(t)
	}
	return tasks, nil
}

func (s *TaskService) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("service.Delete: %w", err)
	}
	return nil
}

func toServiceTask(t repository.Task) Task {
	return Task{
		ID:        t.ID,
		Title:     t.Title,
		Done:      t.Done,
		CreatedAt: t.CreatedAt,
	}
}

// ── In-memory repository ──────────────────────────────
// Used until session 2.2 replaces it with Postgres.
// Satisfies repository.Repository — the service never knows the difference.

type MemoryRepository struct {
	mu    sync.RWMutex
	tasks map[string]repository.Task
	seq   int
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		tasks: make(map[string]repository.Task),
	}
}

func (m *MemoryRepository) Create(_ context.Context, t repository.Task) (repository.Task, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.seq++
	t.ID = fmt.Sprintf("%d", m.seq)
	t.CreatedAt = time.Now()
	m.tasks[t.ID] = t
	return t, nil
}

func (m *MemoryRepository) GetByID(_ context.Context, id string) (repository.Task, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	t, ok := m.tasks[id]
	if !ok {
		return repository.Task{}, fmt.Errorf("task %s not found", id)
	}
	return t, nil
}

func (m *MemoryRepository) List(_ context.Context) ([]repository.Task, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	tasks := make([]repository.Task, 0, len(m.tasks))
	for _, t := range m.tasks {
		tasks = append(tasks, t)
	}
	return tasks, nil
}

func (m *MemoryRepository) Delete(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.tasks[id]; !ok {
		return fmt.Errorf("task %s not found", id)
	}
	delete(m.tasks, id)
	return nil
}
