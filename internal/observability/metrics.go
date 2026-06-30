package observability

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// MountPrometheus registers a placeholder metrics route for phase 5 integration.
func MountPrometheus(r chi.Router) {
	r.Get("/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("# erp-chat metrics placeholder\n"))
	})
}

func Logger() *slog.Logger {
	return slog.Default()
}
