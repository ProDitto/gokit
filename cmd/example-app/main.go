package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/user/goship/pkg/goship"
	"go.uber.org/zap"
)

func main() {
	// 1. Load config
	cfg, err := goship.LoadConfig(".")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// 2. Setup logger
	var logger *zap.Logger
	if cfg.App.Env == "development" {
		logger, _ = zap.NewDevelopment()
	} else {
		logger, _ = zap.NewProduction()
	}
	defer logger.Sync()

	// 3. Create app
	app, err := goship.New(goship.Options{Config: cfg, Logger: logger})
	if err != nil {
		logger.Fatal("failed to create app", zap.Error(err))
	}

	// 4. Register lifecycle hooks
	app.OnStart(func(ctx context.Context) error {
		logger.Info("Executing OnStart hook: connecting to database...")
		time.Sleep(100 * time.Millisecond) // Simulate connection
		logger.Info("Database connection established")
		return nil
	})
	app.OnStop(func(ctx context.Context) error {
		logger.Info("Executing OnStop hook: closing database connection...")
		time.Sleep(100 * time.Millisecond) // Simulate disconnection
		logger.Info("Database connection closed")
		return nil
	})

	// 5. Setup JWT Manager
	tokenManager, err := goship.NewJwtManagerHS(cfg.JWT.Secret, cfg.JWT.TTL)
	if err != nil {
		logger.Fatal("failed to create token manager", zap.Error(err))
	}

	// 6. Setup middleware
	r := app.Router()
	r.Use(goship.RequestID)
	r.Use(goship.WithRequestLogger(logger))
	r.Use(goship.Recoverer)

	// 7. Setup routes
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Welcome to Goship!"))
	})

	// Example login route to get a token
	r.Post("/login", func(w http.ResponseWriter, r *http.Request) {
		// In a real app, you'd validate user credentials here
		claims := map[string]interface{}{"user_id": "12345", "role": "user"}
		token, err := tokenManager.Generate(claims)
		if err != nil {
			http.Error(w, "failed to generate token", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"token": token})
	})

	// Protected routes
	r.Route("/api", func(r chi.Router) {
		r.Use(tokenManager.AuthMiddleware())

		r.Get("/me", func(w http.ResponseWriter, r *http.Request) {
			claims := goship.ClaimsFromContext(r.Context())
			if claims == nil {
				http.Error(w, "could not retrieve claims", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(claims)
		})
	})

	// 8. Register health checks
	app.RegisterHealth("database", func(ctx context.Context) error {
		// Simulate a database check
		return nil
	})
	app.RegisterHealth("cache", func(ctx context.Context) error {
		// Simulate a failing cache check
		return errors.New("cache connection failed")
	})

	r.Get("/healthz", app.HealthzHandler())
	r.Get("/readyz", app.ReadyzHandler())

	// 9. Run server
	ctx := context.Background()
	logger.Info("Starting server", zap.String("port", cfg.Server.Port))
	if err := goship.RunServer(ctx, app); err != nil {
		logger.Fatal("server error", zap.Error(err))
	}
}
