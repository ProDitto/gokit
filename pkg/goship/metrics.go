package goship

import (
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
	httpRequestsTotal   *prometheus.CounterVec
	httpRequestDuration *prometheus.HistogramVec
)

// RegisterPrometheus sets up the Prometheus middleware and /metrics endpoint.
// It initializes standard HTTP metrics collectors and registers them with the
// provided router.
func RegisterPrometheus(router *chi.Mux, appName string) {
	httpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests.",
		},
		[]string{"app", "method", "path", "status_code"}, // Keep original label name
	)

	httpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests in seconds.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"app", "method", "path"},
	)

	router.Use(prometheusMiddleware(appName))
	router.Handle("/metrics", promhttp.Handler())
}

// prometheusMiddleware is an HTTP middleware that records standard request metrics.
// It tracks the total number of requests and the request duration, labeled by
// app name, method, and the chi route pattern for low cardinality.
func prometheusMiddleware(appName string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

			defer func() {
				duration := time.Since(start)
				routePattern := chi.RouteContext(r.Context()).RoutePattern()
				if routePattern == "" {
					routePattern = "unknown"
				}

				statusCode := ww.Status()
				if statusCode == 0 { // Ensure status code is not 0 if not explicitly set
					statusCode = http.StatusOK
				}

				httpRequestsTotal.WithLabelValues(
					appName,
					r.Method,
					routePattern,
					strconv.Itoa(statusCode),
				).Inc()

				httpRequestDuration.WithLabelValues(
					appName,
					r.Method,
					routePattern,
				).Observe(duration.Seconds())
			}()

			next.ServeHTTP(ww, r)
		})
	}
}
