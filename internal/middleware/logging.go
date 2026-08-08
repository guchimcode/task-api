package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5/middleware"
)

// Logging returns a chi-compatible middleware that writes one structured
// JSON log line per request after the handler completes.
// It captures: method, path, status code, response size, duration, request ID.
func Logging(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// wrap w so we can read the status code after the handler writes it
			// Go's ResponseWriter doesn't expose status code after WriteHeader is called
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

			// call the actual handler — everything below runs after it returns
			next.ServeHTTP(ww, r)

			// one log line per request with everything useful for debugging
			logger.InfoContext(r.Context(), "request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", ww.Status(),
				"bytes", ww.BytesWritten(),
				"duration_ms", time.Since(start).Milliseconds(),
				"request_id", middleware.GetReqID(r.Context()),
				"remote_addr", r.RemoteAddr,
			)
		})
	}
}
