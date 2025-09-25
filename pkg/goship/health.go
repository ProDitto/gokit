package goship

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"go.uber.org/zap"
)

// HealthCheckFunc defines the function signature for a health check.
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

// NewHealthChecker creates a new HealthChecker.
func NewHealthChecker(logger *zap.Logger) *HealthChecker {
	return &HealthChecker{
		logger: logger.Named("health"),
		checks: make([]Check, 0),
	}
}

// RegisterHealth adds a new health check.
func (hc *HealthChecker) RegisterHealth(name string, check HealthCheckFunc) {
	hc.mu.Lock()
	defer hc.mu.Unlock()
	hc.checks = append(hc.checks, Check{Name: name, Func: check})
	hc.logger.Info("Registered health check", zap.String("name", name))
}

// CheckStatus represents the result of a single health check.
type CheckStatus struct {
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

// HealthResponse is the JSON response for the health endpoints.
type HealthResponse struct {
	Status string                 `json:"status"`
	Checks map[string]CheckStatus `json:"checks,omitempty"`
}

// healthzHandler provides a simple liveness probe.
func (hc *HealthChecker) healthzHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(HealthResponse{Status: "ok"})
	}
}

// readyzHandler provides a readiness probe that executes all registered checks.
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

