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
	httpRequestsTotal     *prometheus.CounterVec
	httpRequestDuration *prometheus.HistogramVec
)

// RegisterPrometheus sets up Prometheus metrics collection.
// It registers a /metrics endpoint and adds middleware to collect standard HTTP metrics.
func RegisterPrometheus(router *chi.Mux, appName string) {
	httpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests.",
		},
		[]string{"app", "method", "path", "status_code"},
	)

	httpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests in seconds.",
			Buckets: prometheus.DefBuckets, // Default buckets: .005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10
		},
		[]string{"app", "method", "path"},
	)

	router.Use(prometheusMiddleware(appName))
	router.Handle("/metrics", promhttp.Handler())
}

func prometheusMiddleware(appName string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

			next.ServeHTTP(ww, r)

			duration := time.Since(start).Seconds()
			statusCode := ww.Status()
			if statusCode == 0 {
				statusCode = http.StatusOK
			}

			// Use Chi's routing context to get the route pattern for low cardinality.
			routePattern := chi.RouteContext(r.Context()).RoutePattern()
			if routePattern == "" {
				routePattern = "unknown"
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
			).Observe(duration)
		})
	}
}
```
