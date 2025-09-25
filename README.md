# Goship: An Opinionated Go Framework for Production HTTP Services

Goship is a Go library designed to provide developers with a robust and opinionated framework for rapidly building production-capable HTTP services. It offers standardized solutions for common concerns, enabling faster development of secure, observable, and scalable applications.

## Features

- **Application Core**: A central `goship.App` container that wires together all components.
- **Lifecycle Management**: `OnStart` and `OnStop` hooks for controlled startup and graceful shutdown.
- **Robust HTTP Server**: Sensible timeouts and graceful shutdown built-in.
- **Structured Logging**: JSON-based logging with `zap`, including request context propagation (`req_id`).
- **JWT Authentication**: Pluggable middleware for securing endpoints.
- **Prometheus Metrics**: Standard HTTP metrics exposed at a `/metrics` endpoint.
- **Health & Readiness Checks**: `/healthz` and `/readyz` endpoints for Kubernetes and other orchestrators.
- **Protected Pprof**: Securely expose Go's powerful profiling endpoints.
- **Configuration Management**: Load configuration from files (YAML) and environment variables with validation.

## Quickstart

### 1. Installation

```sh
go get github.com/user/goship
```

### 2. Create `config.yaml`

Create a `config.yaml` file in your project root:

```yaml
app:
  name: "example-app"
  env: "development"

server:
  port: "8080"
  readTimeout: 15s
  writeTimeout: 15s
  idleTimeout: 60s
  shutdownTimeout: 10s

jwt:
  secret: "your-super-secret-key-that-is-at-least-32-bytes-long" # Change this in production!
  ttl: 1h

metrics:
  enabled: true

pprof:
  enabled: true # Should be false in production
  protection:
    # For production, use ipWhitelist. For development, basicAuth is fine.
    basicAuth:
      admin: "supersecret"
```

### 3. Create `main.go`

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/user/goship"
	"go.uber.org/zap"
)

func main() {
	// 1. Load configuration
	cfg, err := goship.LoadConfig(".")
	if err != nil {
		panic(fmt.Sprintf("failed to load config: %v", err))
	}

	// 2. Set up logger
	var logger *zap.Logger
	if cfg.App.Env == "development" {
		logger, _ = zap.NewDevelopment()
	} else {
		logger, _ = zap.NewProduction()
	}
	defer logger.Sync()

	// 3. Create the Goship App
	app, err := goship.New(goship.Options{Config: cfg, Logger: logger})
	if err != nil {
		logger.Fatal("failed to create app", zap.Error(err))
	}

	// 4. Register lifecycle hooks
	app.OnStart(func(ctx context.Context) error {
		logger.Info("Executing OnStart hook: connecting to database...")
		return nil
	})
	app.OnStop(func(ctx context.Context) error {
		logger.Info("Executing OnStop hook: disconnecting from database...")
		return nil
	})

	// 5. Set up authentication
	tokenManager, err := goship.NewJwtManagerHS(cfg.JWT.Secret, cfg.JWT.TTL)
	if err != nil {
		logger.Fatal("failed to create token manager", zap.Error(err))
	}

	// 6. Register middleware
	router := app.Router()
	router.Use(goship.RequestID)
	router.Use(goship.WithRequestLogger(logger))
	router.Use(goship.Recoverer)

	// 7. Set up metrics and pprof
	if cfg.Metrics.Enabled {
		goship.RegisterPrometheus(router, cfg.App.Name)
	}
	goship.MountPprof(router, goship.PprofOptions{
		Enabled: cfg.Pprof.Enabled,
		Protection: goship.PprofProtectionOptions{
			BasicAuth:   cfg.Pprof.Protection.BasicAuth,
			APIKey:      cfg.Pprof.Protection.APIKey,
			IPWhitelist: cfg.Pprof.Protection.IPWhitelist,
		},
	})

	// 8. Define routes
	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Welcome to Goship!"))
	})

	// Example login route to get a token
	router.Post("/login", func(w http.ResponseWriter, r *http.Request) {
		// In a real app, you would validate user credentials here
		claims := map[string]interface{}{"user_id": "123", "role": "user"}
		token, err := tokenManager.Generate(claims)
		if err != nil {
			http.Error(w, "Failed to generate token", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"token":"%s"}`, token)
	})

	// Authenticated route
	router.Route("/api", func(r chi.Router) {
		r.Use(tokenManager.AuthMiddleware())
		r.Get("/me", func(w http.ResponseWriter, r *http.Request) {
			claims := goship.ClaimsFromContext(r.Context())
			userID := claims["user_id"]
			fmt.Fprintf(w, "Hello, user %s", userID)
		})
	})

	// 9. Register health checks
	app.RegisterHealth("database", func(ctx context.Context) error { return nil })
	app.RegisterHealth("redis", func(ctx context.Context) error { return errors.New("connection failed") })
	router.Get("/healthz", app.HealthzHandler())
	router.Get("/readyz", app.ReadyzHandler())

	// 10. Run the server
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

Goship uses [Viper](https://github.com/spf13/viper) for configuration, allowing you to manage settings via a file or environment variables.

- **File:** A `config.yaml` (or `.json`, `.toml`) file.
- **Environment Variables:** Override any config value by setting an environment variable prefixed with `GOSHIP_`.
  - Example: `server.port` becomes `GOSHIP_SERVER_PORT`.
  - Example: `jwt.secret` becomes `GOSHIP_JWT_SECRET`.

## Security

For security best practices when using Goship, please refer to the [SECURITY.md](./SECURITY.md) guide.

## Development

This project includes a `Makefile` to simplify common tasks.

- `make build`: Build the example application binary.
- `make test`: Run all unit and integration tests.
- `make lint`: Run `go vet` to analyze the source code.
- `make run-example`: Run the example application.
- `make tidy`: Tidy the `go.mod` file.
- `make clean`: Clean build artifacts.
