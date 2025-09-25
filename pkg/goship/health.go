package goship

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"go.uber.org/zap"
)

// HealthCheckFunc defines the signature for a function that performs a health check.
// It should return an error if the check fails.
type HealthCheckFunc func(ctx context.Context) error

// Check represents a single registered health check.
type Check struct {
	Name string
	Func HealthCheckFunc
}

// HealthChecker manages the registration and execution of health checks.
type HealthChecker struct {
	mu     sync.RWMutex
	checks []Check
	logger *zap.Logger
}

// CheckStatus represents the result of an individual health check.
type CheckStatus struct {
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

// HealthResponse is the top-level JSON structure for health endpoint responses.
type HealthResponse struct {
	Status string                 `json:"status"`
	Checks map[string]CheckStatus `json:"checks,omitempty"`
}

// NewHealthChecker creates a new HealthChecker instance.
func NewHealthChecker(logger *zap.Logger) *HealthChecker {
	return &HealthChecker{
		logger: logger.Named("health"),
		checks: make([]Check, 0), // Initialize checks slice
	}
}

// RegisterHealth adds a new health check to be executed by the readiness probe.
// This method is safe for concurrent use.
func (hc *HealthChecker) RegisterHealth(name string, check HealthCheckFunc) {
	hc.mu.Lock()
	defer hc.mu.Unlock()
	hc.checks = append(hc.checks, Check{Name: name, Func: check})
	hc.logger.Info("Registered health check", zap.String("name", name)) // Keep original log
}

// healthzHandler returns an HTTP handler for the liveness probe (/healthz).
// It always returns a 200 OK status to indicate the service is running.
func (hc *HealthChecker) healthzHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(HealthResponse{Status: "ok"})
	}
}

// readyzHandler returns an HTTP handler for the readiness probe (/readyz).
// It executes all registered health checks concurrently with a timeout.
func (hc *HealthChecker) readyzHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		hc.mu.RLock()
		defer hc.mu.RUnlock()

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		overallStatus := "ok"
		httpStatus := http.StatusOK
		checkResults := make(map[string]CheckStatus)

		var wg sync.WaitGroup
		var mu sync.Mutex // To protect checkResults map

		for _, check := range hc.checks {
			wg.Add(1)
			go func(c Check) {
				defer wg.Done()
				err := c.Func(ctx)

				mu.Lock()
				defer mu.Unlock()

				if err != nil {
					checkResults[c.Name] = CheckStatus{Status: "error", Error: err.Error()}
					overallStatus = "error"
					httpStatus = http.StatusServiceUnavailable
				} else {
					checkResults[c.Name] = CheckStatus{Status: "ok"}
				}
			}(check)
		}

		wg.Wait()

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(httpStatus)
		json.NewEncoder(w).Encode(HealthResponse{
			Status: overallStatus,
			Checks: checkResults,
		})
	}
}
