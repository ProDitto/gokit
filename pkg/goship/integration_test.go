package goship

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// setupTestApp creates a full goship App with a test server.
// It returns the app, the server URL, and a teardown function.
func setupTestApp(t *testing.T) (*App, string, func()) {
	cfg := &Config{
		App: AppConfig{
			Name: "integration-test-app",
			Env:  "test",
		},
		Server: ServerConfig{
			Port:            "0", // Use a random free port
			ReadTimeout:     5 * time.Second,
			WriteTimeout:    5 * time.Second,
			IdleTimeout:     10 * time.Second,
			ShutdownTimeout: 2 * time.Second,
		},
		JWT: JWTConfig{
			Secret: "test-secret-key-that-is-long-enough",
			TTL:    1 * time.Minute,
		},
		Metrics: MetricsConfig{
			Enabled: true,
		},
		Pprof: PprofConfig{
			Enabled: true,
			Protection: PprofProtectionConfig{
				BasicAuth: map[string]string{"debug": "secret"},
			},
		},
	}
	err := cfg.Validate()
	require.NoError(t, err)

	app, err := New(Options{Config: cfg, Logger: zap.NewNop()})
	require.NoError(t, err)

	// Setup routes
	tokenManager, err := NewJwtManagerHS(cfg.JWT.Secret, cfg.JWT.TTL)
	require.NoError(t, err)

	app.Router().Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("hello"))
	})
	app.Router().Post("/login", func(w http.ResponseWriter, r *http.Request) {
		// In a real app, you'd validate user/pass
		claims := map[string]interface{}{"user_id": "123", "role": "user"}
		token, err := tokenManager.Generate(claims)
		if err != nil {
			http.Error(w, "failed to generate token", http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"token": token})
	})
	app.Router().With(tokenManager.AuthMiddleware()).Get("/api/me", func(w http.ResponseWriter, r *http.Request) {
		claims := ClaimsFromContext(r.Context())
		json.NewEncoder(w).Encode(claims)
	})

	// Setup health checks
	app.RegisterHealth("database", func(ctx context.Context) error { return nil })
	app.RegisterHealth("cache", func(ctx context.Context) error { return fmt.Errorf("cache disconnected") })
	app.Router().Get("/healthz", app.HealthzHandler())
	app.Router().Get("/readyz", app.ReadyzHandler())

	// Setup metrics and pprof
	RegisterPrometheus(app.Router(), app.config.App.Name)
	MountPprof(app.Router(), app.config.Pprof)

	// Start server
	server := &http.Server{
		Handler: app.Router(),
	}
	listener, err := net.Listen("tcp", ":0")
	require.NoError(t, err)
	serverURL := fmt.Sprintf("http://%s", listener.Addr().String())

	go func() {
		if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
			t.Logf("Test server error: %v", err)
		}
	}()

	teardown := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		server.Shutdown(ctx)
	}

	return app, serverURL, teardown
}

func TestIntegration_AllFeatures(t *testing.T) {
	_, serverURL, teardown := setupTestApp(t)
	defer teardown()

	client := &http.Client{Timeout: 2 * time.Second}

	t.Run("Public Endpoint", func(t *testing.T) {
		resp, err := client.Get(serverURL + "/")
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		body, _ := io.ReadAll(resp.Body)
		assert.Equal(t, "hello", string(body))
	})

	var authToken string
	t.Run("Authentication Flow", func(t *testing.T) {
		// Login to get a token
		resp, err := client.Post(serverURL+"/login", "application/json", nil)
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var tokenResp map[string]string
		err = json.NewDecoder(resp.Body).Decode(&tokenResp)
		require.NoError(t, err)
		authToken = tokenResp["token"]
		require.NotEmpty(t, authToken)

		// Access protected route without token
		req, _ := http.NewRequest("GET", serverURL+"/api/me", nil)
		resp, err = client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

		// Access protected route with token
		req, _ = http.NewRequest("GET", serverURL+"/api/me", nil)
		req.Header.Set("Authorization", "Bearer "+authToken)
		resp, err = client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var claims map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&claims)
		require.NoError(t, err)
		assert.Equal(t, "123", claims["user_id"])
		assert.Equal(t, "user", claims["role"])
	})

	t.Run("Health and Readiness Checks", func(t *testing.T) {
		// Liveness check (/healthz) should always pass
		resp, err := client.Get(serverURL + "/healthz")
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		var healthResp HealthResponse
		err = json.NewDecoder(resp.Body).Decode(&healthResp)
		require.NoError(t, err)
		assert.Equal(t, "ok", healthResp.Status)

		// Readiness check (/readyz) should fail because one check fails
		resp, err = client.Get(serverURL + "/readyz")
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)
		var readyResp HealthResponse
		err = json.NewDecoder(resp.Body).Decode(&readyResp)
		require.NoError(t, err)
		assert.Equal(t, "error", readyResp.Status)
		require.Contains(t, readyResp.Checks, "database")
		require.Contains(t, readyResp.Checks, "cache")
		assert.Equal(t, "ok", readyResp.Checks["database"].Status)
		assert.Equal(t, "error", readyResp.Checks["cache"].Status)
		assert.Equal(t, "cache disconnected", readyResp.Checks["cache"].Error)
	})

	t.Run("Prometheus Metrics", func(t *testing.T) {
		// Make a request to generate a metric
		resp, err := client.Get(serverURL + "/")
		require.NoError(t, err)
		resp.Body.Close()

		// Check the /metrics endpoint
		resp, err = client.Get(serverURL + "/metrics")
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		body, _ := io.ReadAll(resp.Body)
		bodyStr := string(body)
		assert.Contains(t, bodyStr, `http_requests_total{app="integration-test-app",code="200",method="GET",path="/"}`)
	})

	t.Run("Protected Pprof", func(t *testing.T) {
		// Access without auth
		resp, err := client.Get(serverURL + "/debug/pprof/")
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

		// Access with wrong auth
		req, _ := http.NewRequest("GET", serverURL+"/debug/pprof/", nil)
		req.SetBasicAuth("debug", "wrong-password")
		resp, err = client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

		// Access with correct auth
		req, _ = http.NewRequest("GET", serverURL+"/debug/pprof/", nil)
		req.SetBasicAuth("debug", "secret")
		resp, err = client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})
}

