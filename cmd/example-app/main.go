package main

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/user/goship"
	"go.uber.org/zap"
)

func main() {
	// Load configuration
	cfg, err := goship.LoadConfig(".")
	if err != nil {
		// Use a temporary logger for startup errors
		tempLogger, _ := zap.NewProduction()
		tempLogger.Fatal("Failed to load configuration", zap.Error(err))
	}

	// Setup logger
	var logger *zap.Logger
	if cfg.App.Env == "development" {
		logger, err = zap.NewDevelopment()
	} else {
		logger, err = zap.NewProduction()
	}
	if err != nil {
		panic(fmt.Sprintf("Failed to create logger: %v", err))
	}
	defer logger.Sync()

	// Create a new goship App
	app, err := goship.New(goship.Options{
		Config: cfg,
		Logger: logger,
	})
	if err != nil {
		logger.Fatal("Failed to create app", zap.Error(err))
	}

	// Register lifecycle hooks
	app.OnStart(func(ctx context.Context) error {
		app.Logger().Info("Executing OnStart hook: connecting to services...")
		// Simulate connecting to a database
		time.Sleep(100 * time.Millisecond)
		app.Logger().Info("OnStart hook completed.")
		return nil
	})

	app.OnStop(func(ctx context.Context) error {
		app.Logger().Info("Executing OnStop hook: disconnecting from services...")
		// Simulate gracefully closing connections
		time.Sleep(100 * time.Millisecond)
		app.Logger().Info("OnStop hook completed.")
		return nil
	})

	// Setup middleware
	app.Router().Use(goship.RequestID)
	app.Router().Use(goship.WithRequestLogger(app.Logger()))
	app.Router().Use(goship.Recoverer)

	// Setup routes
	app.Router().Get("/", func(w http.ResponseWriter, r *http.Request) {
		goship.LoggerFromContext(r.Context()).Info("Hello from root handler")
		fmt.Fprintf(w, "Welcome to Goship! App: %s, Env: %s", cfg.App.Name, cfg.App.Env)
	})

	// Setup health checks
	app.RegisterHealth("database", func(ctx context.Context) error {
		// In a real app, you would ping your database here.
		// For this example, we'll just simulate a successful check.
		return nil
	})

	app.RegisterHealth("cache", func(ctx context.Context) error {
		// In a real app, you would check your cache connection here.
		return nil
	})

	// Mount health check endpoints
	app.Router().Get("/healthz", app.HealthzHandler())
	app.Router().Get("/readyz", app.ReadyzHandler())

	// Run the server
	if err := goship.RunServer(context.Background(), app); err != nil {
		app.Logger().Fatal("Server failed", zap.Error(err))
	}
}

