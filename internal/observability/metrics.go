package observability

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	httpRequests = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "erpchat_http_requests_total",
		Help: "Total HTTP requests",
	}, []string{"method", "path", "status"})
	chatMessages = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "erpchat_chat_messages_total",
		Help: "Chat messages processed",
	}, []string{"route", "tenant_id"})
	httpDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "erpchat_http_duration_seconds",
		Help:    "HTTP request duration",
		Buckets: prometheus.DefBuckets,
	}, []string{"method", "path"})
)

func MountPrometheus(r chi.Router) {
	r.Handle("/metrics", promhttp.Handler())
}

func MetricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		path := r.URL.Path
		if route := chi.RouteContext(r.Context()); route != nil && route.RoutePattern() != "" {
			path = route.RoutePattern()
		}
		status := strconv.Itoa(ww.Status())
		httpRequests.WithLabelValues(r.Method, path, status).Inc()
		httpDuration.WithLabelValues(r.Method, path).Observe(time.Since(start).Seconds())
	})
}

func RecordChatMessage(route, tenantID string) {
	chatMessages.WithLabelValues(route, tenantID).Inc()
}

func Logger() *slog.Logger {
	return slog.Default()
}
