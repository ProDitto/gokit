package main

import (
	"context"
	"encoding/json"
	"errors" // Kept for the failing health check example
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/user/goship/pkg/goship"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func main() {
	// --- Configuration ---
	cfg, err := goship.LoadConfig(".")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	// --- Logger ---
	var logger *zap.Logger
	if cfg.App.Env == "development" {
		config := zap.NewDevelopmentConfig()
		config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		logger, _ = config.Build()
	} else {
		logger, _ = zap.NewProduction()
	}
	defer logger.Sync()

	// --- Application ---
	app, err := goship.New(goship.Options{Config: cfg, Logger: logger})
	if err != nil {
		app.Logger().Fatal("failed to create app", zap.Error(err))
	}

	// --- Lifecycle Hooks ---
	app.OnStart(func(ctx context.Context) error {
		app.Logger().Info("Executing OnStart hook: connecting to database...")
		// Simulate connection delay
		time.Sleep(100 * time.Millisecond)
		app.Logger().Info("Database connection established.")
		return nil
	})

	app.OnStop(func(ctx context.Context) error {
		app.Logger().Info("Executing OnStop hook: closing database connection...")
		// Simulate disconnection delay
		time.Sleep(100 * time.Millisecond)
		app.Logger().Info("Database connection closed.")
		return nil
	})

	// --- Authentication ---
	tokenManager, err := goship.NewJwtManagerHS(cfg.JWT.Secret, cfg.JWT.TTL)
	if err != nil {
		app.Logger().Fatal("failed to create token manager", zap.Error(err))
	}

	// --- Middleware ---
	app.Router().Use(goship.RequestID)
	app.Router().Use(goship.WithRequestLogger(app.Logger()))
	app.Router().Use(goship.Recoverer)

	// --- Prometheus Metrics ---
	if cfg.Metrics.Enabled {
		goship.RegisterPrometheus(app.Router(), cfg.App.Name)
		app.Logger().Info("Prometheus metrics enabled", zap.String("path", "/metrics"))
	}

	// --- Routes ---
	app.Router().Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Welcome to Goship!"))
	})

	// Public route to get a token
	app.Router().Post("/login", func(w http.ResponseWriter, r *http.Request) {
		// In a real app, you'd validate user credentials here
		claims := map[string]interface{}{
			"user_id": "12345",
			"role":    "user",
		}
		token, err := tokenManager.Generate(claims)
		if err != nil {
			http.Error(w, "Failed to generate token", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json") // Keep original for robustness
		json.NewEncoder(w).Encode(map[string]string{"token": token})
	})

	// Protected route group
	app.Router().Group(func(r chi.Router) {
		r.Use(tokenManager.AuthMiddleware())
		r.Get("/api/me", func(w http.ResponseWriter, r *http.Request) {
			claims := goship.ClaimsFromContext(r.Context())
			if claims == nil {
				http.Error(w, "Unauthorized", http.StatusUnauthorized) // Adopt attempted error message
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(claims)
		})
	})

	// --- Health Checks ---
	app.RegisterHealth("database", func(ctx context.Context) error {
		// Simulate a successful database check
		return nil
	})
	app.RegisterHealth("cache", func(ctx context.Context) error {
		// Simulate a failing cache check (kept original behavior)
		return errors.New("cache connection failed")
	})

	app.Router().Get("/healthz", app.HealthzHandler())
	app.Router().Get("/readyz", app.ReadyzHandler())

	// --- Run Server ---
	ctx := context.Background()
	app.Logger().Info("Starting server", zap.String("port", cfg.Server.Port)) // Keep original useful log
	if err := goship.RunServer(ctx, app); err != nil {
		app.Logger().Fatal("server error", zap.Error(err))
	}

	app.Logger().Info("Server shut down gracefully") // Add graceful shutdown log
}

