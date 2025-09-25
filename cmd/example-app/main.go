package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/user/goship"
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
		logger.Fatal("failed to create app", zap.Error(err))
	}

	// --- Lifecycle Hooks ---
	app.OnStart(func(ctx context.Context) error {
		logger.Info("Executing OnStart hook: connecting to database...")
		// Simulate connection delay
		time.Sleep(100 * time.Millisecond)
		logger.Info("Database connection established.")
		return nil
	})

	app.OnStop(func(ctx context.Context) error {
		logger.Info("Executing OnStop hook: closing database connection...")
		// Simulate disconnection delay
		time.Sleep(100 * time.Millisecond)
		logger.Info("Database connection closed.")
		return nil
	})

	// --- Authentication ---
	tokenManager, err := goship.NewJwtManagerHS(cfg.JWT.Secret, cfg.JWT.TTL)
	if err != nil {
		logger.Fatal("failed to create token manager", zap.Error(err))
	}

	// --- Middleware ---
	r := app.Router()
	r.Use(goship.RequestID)
	r.Use(goship.WithRequestLogger(app.Logger()))
	r.Use(goship.Recoverer)

	// --- Prometheus Metrics ---
	if cfg.Metrics.Enabled {
		goship.RegisterPrometheus(r, cfg.App.Name)
		app.Logger().Info("Prometheus metrics enabled", zap.String("path", "/metrics"))
	}

	// --- Mount pprof endpoints ---
	goship.MountPprof(r, goship.PprofOptions{
		Enabled: cfg.Pprof.Enabled,
		Protection: goship.PprofProtectionOptions{
			BasicAuth:   cfg.Pprof.Protection.BasicAuth,
			APIKey:      cfg.Pprof.Protection.APIKey,
			IPWhitelist: cfg.Pprof.Protection.IPWhitelist,
		},
	})

	// --- Routes ---
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Welcome to Goship!"))
	})

	r.Post("/login", func(w http.ResponseWriter, r *http.Request) {
		// In a real app, you'd validate user credentials here
		claims := map[string]interface{}{
			"user_id": "123",
			"role":    "user",
		}
		token, err := tokenManager.Generate(claims)
		if err != nil {
			http.Error(w, "Failed to generate token", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"token":"%s"}`, token)
	})

	r.Route("/api", func(r chi.Router) {
		r.Use(tokenManager.AuthMiddleware())
		r.Get("/me", func(w http.ResponseWriter, r *http.Request) {
			claims := goship.ClaimsFromContext(r.Context())
			if claims == nil {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			userID := claims["user_id"]
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"message":"Welcome user %s"}`, userID)
		})
	})

	// --- Health Checks ---
	app.RegisterHealth("database", func(ctx context.Context) error {
		// Simulate a successful database check
		return nil
	})
	app.RegisterHealth("redis", func(ctx context.Context) error {
		// Simulate a failed check
		return errors.New("failed to connect to redis")
	})
	r.Get("/healthz", app.HealthzHandler())
	r.Get("/readyz", app.ReadyzHandler())

	// --- Run Server ---
	ctx, stop := context.WithCancel(context.Background())
	defer stop()

	app.Logger().Info("Starting server", zap.String("port", cfg.Server.Port))
	if err := goship.RunServer(ctx, app); err != nil {
		logger.Error("server error", zap.Error(err))
		os.Exit(1)
	}

	logger.Info("Server shut down gracefully")
}

