package goship

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/require"
)

func TestPrometheusMiddleware(t *testing.T) {
	router := chi.NewRouter()
	appName := "test-app"

	// Reset collectors for clean test
	httpRequestsTotal.Reset()
	httpRequestDuration.Reset()

	router.Use(prometheusMiddleware(appName))
	router.Get("/test", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})
	router.Get("/notfound", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte("not found"))
	})

	// Make requests
	req1 := httptest.NewRequest("GET", "/test", nil)
	rr1 := httptest.NewRecorder()
	router.ServeHTTP(rr1, req1)
	require.Equal(t, http.StatusOK, rr1.Code)

	req2 := httptest.NewRequest("GET", "/notfound", nil)
	rr2 := httptest.NewRecorder()
	router.ServeHTTP(rr2, req2)
	require.Equal(t, http.StatusNotFound, rr2.Code)

	// Validate counter
	expectedCounter := `
		# HELP http_requests_total Total number of HTTP requests made.
		# TYPE http_requests_total counter
		http_requests_total{app="test-app",code="200",method="GET",path="/test"} 1
		http_requests_total{app="test-app",code="404",method="GET",path="/notfound"} 1
	`
	err := testutil.CollectAndCompare(httpRequestsTotal, strings.NewReader(expectedCounter), "http_requests_total")
	require.NoError(t, err)

	// Validate histogram count
	require.Equal(t, float64(1), testutil.ToFloat64(httpRequestDuration.WithLabelValues(appName, "GET", "/test")))
	require.Equal(t, float64(1), testutil.ToFloat64(httpRequestDuration.WithLabelValues(appName, "GET", "/notfound")))
}

