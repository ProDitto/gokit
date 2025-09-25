package goship

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestHealthChecker_RegisterHealth(t *testing.T) {
	logger := zap.NewNop()
	hc := NewHealthChecker(logger)

	if len(hc.checks) != 0 {
		t.Errorf("Expected 0 checks, got %d", len(hc.checks))
	}

	hc.RegisterHealth("test1", func(ctx context.Context) error { return nil })
	if len(hc.checks) != 1 {
		t.Errorf("Expected 1 check, got %d", len(hc.checks))
	}
	if hc.checks[0].Name != "test1" {
		t.Errorf("Expected check name 'test1', got '%s'", hc.checks[0].Name)
	}
}

func TestHealthChecker_healthzHandler(t *testing.T) {
	logger := zap.NewNop()
	hc := NewHealthChecker(logger)
	handler := hc.healthzHandler()

	req := httptest.NewRequest("GET", "/healthz", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	expected := `{"status":"ok"}` + "\n"
	if rr.Body.String() != expected {
		t.Errorf("handler returned unexpected body: got %v want %v", rr.Body.String(), expected)
	}
}

func TestHealthChecker_readyzHandler_Success(t *testing.T) {
	logger := zap.NewNop()
	hc := NewHealthChecker(logger)
	hc.RegisterHealth("db", func(ctx context.Context) error { return nil })
	hc.RegisterHealth("cache", func(ctx context.Context) error { return nil })

	handler := hc.readyzHandler()
	req := httptest.NewRequest("GET", "/readyz", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var resp HealthResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to unmarshal response body: %v", err)
	}

	if resp.Status != "ok" {
		t.Errorf("Expected overall status 'ok', got '%s'", resp.Status)
	}
	if len(resp.Checks) != 2 {
		t.Errorf("Expected 2 checks, got %d", len(resp.Checks))
	}
	if resp.Checks["db"].Status != "ok" {
		t.Errorf("Expected db status 'ok', got '%s'", resp.Checks["db"].Status)
	}
	if resp.Checks["cache"].Status != "ok" {
		t.Errorf("Expected cache status 'ok', got '%s'", resp.Checks["cache"].Status)
	}
}

func TestHealthChecker_readyzHandler_Failure(t *testing.T) {
	logger := zap.NewNop()
	hc := NewHealthChecker(logger)
	failErr := errors.New("connection failed")
	hc.RegisterHealth("db", func(ctx context.Context) error { return nil })
	hc.RegisterHealth("cache", func(ctx context.Context) error { return failErr })

	handler := hc.readyzHandler()
	req := httptest.NewRequest("GET", "/readyz", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusServiceUnavailable {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusServiceUnavailable)
	}

	var resp HealthResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to unmarshal response body: %v", err)
	}

	if resp.Status != "error" {
		t.Errorf("Expected overall status 'error', got '%s'", resp.Status)
	}
	if len(resp.Checks) != 2 {
		t.Errorf("Expected 2 checks, got %d", len(resp.Checks))
	}
	if resp.Checks["db"].Status != "ok" {
		t.Errorf("Expected db status 'ok', got '%s'", resp.Checks["db"].Status)
	}
	if resp.Checks["cache"].Status != "error" {
		t.Errorf("Expected cache status 'error', got '%s'", resp.Checks["cache"].Status)
	}
	if resp.Checks["cache"].Error != failErr.Error() {
		t.Errorf("Expected cache error '%s', got '%s'", failErr.Error(), resp.Checks["cache"].Error)
	}
}

func TestHealthChecker_readyzHandler_Timeout(t *testing.T) {
	logger := zap.NewNop()
	hc := NewHealthChecker(logger)
	hc.RegisterHealth("slow_service", func(ctx context.Context) error {
		select {
		case <-time.After(10 * time.Second):
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})

	handler := hc.readyzHandler()
	req := httptest.NewRequest("GET", "/readyz", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusServiceUnavailable {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusServiceUnavailable)
	}

	var resp HealthResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to unmarshal response body: %v", err)
	}

	if resp.Status != "error" {
		t.Errorf("Expected overall status 'error', got '%s'", resp.Status)
	}
	if resp.Checks["slow_service"].Error != context.DeadlineExceeded.Error() {
		t.Errorf("Expected error '%s', got '%s'", context.DeadlineExceeded.Error(), resp.Checks["slow_service"].Error)
	}
}

