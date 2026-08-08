package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/guchimcode/task-api/internal/handler"
	"github.com/guchimcode/task-api/internal/service"
)

// newTestRouter wires up a real router with an in-memory repo.
// No mocking — we test the full stack minus the database.
func newTestRouter() http.Handler {
	repo := service.NewMemoryRepository()
	svc := service.New(repo)
	h := handler.New(svc)
	return handler.NewRouter(h)
}

func TestHealth(t *testing.T) {
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	newTestRouter().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rr.Code)
	}
}

func TestCreateTask(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{"valid task", `{"title":"buy milk"}`, http.StatusCreated},
		{"empty title", `{"title":""}`, http.StatusBadRequest},
		{"missing title", `{}`, http.StatusBadRequest},
		{"invalid JSON", `{bad json}`, http.StatusBadRequest},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rr := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/tasks",
				bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")

			newTestRouter().ServeHTTP(rr, req)

			if rr.Code != tc.wantStatus {
				t.Errorf("status = %d, want %d (body: %s)",
					rr.Code, tc.wantStatus, rr.Body.String())
			}
		})
	}
}

func TestListTasks(t *testing.T) {
	router := newTestRouter()

	// create two tasks first
	for _, title := range []string{"task one", "task two"} {
		body := `{"title":"` + title + `"}`
		req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(httptest.NewRecorder(), req)
	}

	// now list
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/tasks", nil)
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}

	var tasks []map[string]any
	if err := json.NewDecoder(rr.Body).Decode(&tasks); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if len(tasks) != 2 {
		t.Errorf("got %d tasks, want 2", len(tasks))
	}
}

func TestGetByID_NotFound(t *testing.T) {
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/tasks/999", nil)
	newTestRouter().ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rr.Code)
	}
}

func TestDeleteTask(t *testing.T) {
	router := newTestRouter()

	// create a task
	body := bytes.NewBufferString(`{"title":"to be deleted"}`)
	req := httptest.NewRequest(http.MethodPost, "/tasks", body)
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	var created map[string]any
	json.NewDecoder(rr.Body).Decode(&created)
	id := created["id"].(string)

	// delete it
	rr = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodDelete, "/tasks/"+id, nil)
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Errorf("delete status = %d, want 204", rr.Code)
	}

	// confirm it's gone
	rr = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/tasks/"+id, nil)
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("get after delete = %d, want 404", rr.Code)
	}
}
