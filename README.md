# Goship

Goship is a Go library designed to provide developers with a robust and opinionated framework for rapidly building production-capable HTTP services. It offers standardized solutions for common concerns, enabling faster development of secure, observable, and scalable applications.

## Features

- **Application Core**: A central `goship.App` container that wires together all components.
- **Lifecycle Management**: `OnStart` and `OnStop` hooks for controlled startup and graceful shutdown.
- **Robust HTTP Server**: Sensible timeouts and graceful shutdown built-in.
- **Structured Logging**: JSON-based logging with `zap`, including request-scoped loggers and context propagation.
- **JWT Authentication**: Pluggable middleware for securing endpoints with HS256 JWTs.
- **Prometheus Metrics**: Automatic collection of standard HTTP metrics (`http_requests_total`, `http_request_duration_seconds`).
- **Health & Readiness Checks**: Kubernetes-compatible `/healthz` and `/readyz` endpoints with custom check registration.
- **Protected Pprof**: Securely expose Go's profiling endpoints (`/debug/pprof`) with optional protection.
- **Configuration Management**: Load configuration from files (YAML) and environment variables with built-in validation.

## Quickstart

### 1. Installation

```sh
go get github.com/user/goship
```

### 2. Create `config.yaml`

Create a configuration file for your application.

```yaml
app:
  name: "example-app"
  env: "development"

server:
  port: "8080"
  read_timeout: "15s"
  write_timeout: "15s"
  idle_timeout: "60s"
  shutdown_timeout: "10s"

jwt:
  secret: "your-super-secret-key-that-is-at-least-32-bytes-long"
  ttl: "1h"

metrics:
  enabled: true

pprof:
  enabled: true # Should be false in production
  protection:
    basic_auth:
      admin: "supersecret"
```

### 3. Create `main.go`

This example demonstrates setting up a simple server with a protected endpoint and a health check.

```go
package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/user/goship"
	"go.uber.org/zap"
)

func main() {
	// 1. Load Configuration
	cfg, err := goship.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// 2. Initialize Logger
	var logger *zap.Logger
	if cfg.App.Env == "development" {
		logger, _ = zap.NewDevelopment()
	} else {
		logger, _ = zap.NewProduction()
	}
	defer logger.Sync()

	// 3. Create Goship App
	app, err := goship.New(goship.Options{Config: cfg, Logger: logger})
	if err != nil {
		logger.Fatal("failed to create app", zap.Error(err))
	}

	// 4. Register Lifecycle Hooks (e.g., for DB connections)
	app.OnStart(func(ctx context.Context) error {
		logger.Info("Executing startup tasks...")
		// e.g., connect to database
		return nil
	})
	app.OnStop(func(ctx context.Context) error {
		logger.Info("Executing shutdown tasks...")
		// e.g., close database connections
		return nil
	})

	// 5. Setup Middleware & Authentication
	tokenManager, err := goship.NewJwtManagerHS(cfg.JWT.Secret, cfg.JWT.TTL)
	if err != nil {
		logger.Fatal("failed to create token manager", zap.Error(err))
	}
	app.Router().Use(goship.RequestID)
	app.Router().Use(goship.WithRequestLogger(logger))
	app.Router().Use(goship.Recoverer)

	// 6. Define Routes
	// Public route
	app.Router().Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Welcome to Goship!"))
	})

	// Login route to get a token
	app.Router().Post("/login", func(w http.ResponseWriter, r *http.Request) {
		claims := map[string]interface{}{"user_id": "12345"}
		token, err := tokenManager.Generate(claims)
		if err != nil {
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"token": token})
	})

	// Protected route
	app.Router().With(tokenManager.AuthMiddleware()).Get("/api/me", func(w http.ResponseWriter, r *http.Request) {
		claims := goship.ClaimsFromContext(r.Context())
		json.NewEncoder(w).Encode(claims)
	})

	// 7. Setup Health, Metrics, and Pprof
	app.RegisterHealth("database", func(ctx context.Context) error {
		// a real check would ping the database
		return nil
	})
	app.Router().Get("/healthz", app.HealthzHandler())
	app.Router().Get("/readyz", app.ReadyzHandler())

	if cfg.Metrics.Enabled {
		goship.RegisterPrometheus(app.Router(), cfg.App.Name)
	}
	if cfg.Pprof.Enabled {
		goship.MountPprof(app.Router(), cfg.Pprof)
	}

	// 8. Run the Server
	if err := goship.RunServer(context.Background(), app); err != nil {
		logger.Fatal("server failed", zap.Error(err))
	}
}
```

### 4. Run the Application

```sh
go run main.go
```

## Configuration

Goship uses [Viper](https://github.com/spf13/viper) for configuration, allowing you to manage settings via a configuration file or environment variables.

### File (`config.yaml`)

The structure is defined in `pkg/goship/config.go`. See the Quickstart for an example.

### Environment Variables

Environment variables can override file settings. They must be prefixed with `GOSHIP_` and use `_` as a separator.

- `GOSHIP_APP_NAME` -> `app.name`
- `GOSHIP_SERVER_PORT` -> `server.port`
- `GOSHIP_JWT_SECRET` -> `jwt.secret`

## Development

A `Makefile` is provided for common development tasks.

- `make build`: Build the example application binary.
- `make test`: Run all unit and integration tests.
- `make lint`: Run `go vet` to check for issues.
- `make run-example`: Run the example application.
- `make tidy`: Tidy the `go.mod` file.
- `make clean`: Clean build artifacts.
