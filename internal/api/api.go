package api

import (
	stdjson "encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/guchimcode/task-api/internal/store"
)

type API struct{ store store.Store }

func New(s store.Store) *API { return &API{store: s} }

func (a *API) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		json(w, 200, map[string]string{"status": "ok"})
	})

	r.Post("/tasks", a.createTask)
	r.Get("/tasks", a.listTasks)

	return r
}

func (a *API) createTask(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Title string `json:"title"`
	}
	if err := stdjson.NewDecoder(r.Body).Decode(&body); err != nil || body.Title == "" {
		json(w, 400, map[string]string{"error": "title required"})
		return
	}
	task, err := a.store.Create(r.Context(), body.Title)
	if err != nil {
		json(w, 500, map[string]string{"error": "could not create task"})
		return
	}
	json(w, 201, task)
}

func (a *API) listTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := a.store.List(r.Context())
	if err != nil {
		json(w, 500, map[string]string{"error": "could not list tasks"})
		return
	}
	json(w, 200, tasks)
}

func json(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	enc := stdjson.NewEncoder(w)
	enc.Encode(v)
}
