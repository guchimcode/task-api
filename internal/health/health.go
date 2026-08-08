package health

import (
	"context"
	"encoding/json"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Checker tracks service readiness and handles liveness/readiness probe endpoints.
// It is the bridge between the shutdown signal handler and the HTTP layer.
type Checker struct {
	ready atomic.Bool   // true = accept traffic, false = draining or not started
	db    *pgxpool.Pool // used to ping DB on every /ready request
	start time.Time     // server start time, reported in /health response
}

// New creates a Checker. ready defaults to false — the server starts not ready.
// Call SetReady(true) only after ListenAndServe is running.
func New(db *pgxpool.Pool) *Checker {
	return &Checker{db: db, start: time.Now()}
}

// SetReady flips the readiness flag.
// Called with true after the server starts listening.
// Called with false immediately when SIGTERM is received — before Shutdown.
// atomic.Bool makes this safe to call from any goroutine.
func (c *Checker) SetReady(ready bool) {
	c.ready.Store(ready)
}

// LivenessHandler responds to /health.
// Returns 200 as long as the process is running.
// Kubernetes restarts the container only if this fails.
// We never fail this intentionally — it would cause an unwanted restart.
func (c *Checker) LivenessHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "alive",
		"uptime": time.Since(c.start).Round(time.Second).String(),
	})
}

// ReadinessHandler responds to /ready.
// Returns 503 if not ready — load balancer stops routing here.
// Returns 503 if DB is unreachable — broken pool should not serve traffic.
// Returns 200 only when both conditions pass.
func (c *Checker) ReadinessHandler(w http.ResponseWriter, r *http.Request) {
	// check readiness flag first — fast path, no network call
	if !c.ready.Load() {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"status": "not ready",
			"reason": "shutting down",
		})
		return
	}

	// check DB connectivity — only if pool is wired (nil in unit tests)
	if c.db != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := c.db.Ping(ctx); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{
				"status": "not ready",
				"reason": "database unreachable",
			})
			return
		}
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ready",
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
