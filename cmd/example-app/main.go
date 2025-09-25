package main

import (
	"context"
	"log"
	"net/http"

	"github.com/user/goship/pkg/goship"
	"go.uber.org/zap"
)

func main() {
	// Load configuration
	cfg, err := goship.LoadConfig(".")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Initialize logger
	var logger *zap.Logger
	if cfg.App.Env == "development" {
		logger, err = zap.NewDevelopment()
	} else {
		logger, err = zap.NewProduction()
	}
	if err != nil {
		log.Fatalf("failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	// Create a new app
	app, err := goship.New(goship.Options{
		Config: cfg,
		Logger: logger,
	})
	if err != nil {
		logger.Fatal("failed to create app", zap.Error(err))
	}

	// Example: Register a simple start and stop hook
	app.OnStart(func(ctx context.Context) error {
		app.Logger().Info("Executing example start hook")
		// In a real app, you might initialize a database connection here
		return nil
	})

	app.OnStop(func(ctx context.Context) error {
		app.Logger().Info("Executing example stop hook")
		// In a real app, you might close database connections here
		return nil
	})

	// Example: Setup a simple route
	app.Router().Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Welcome to Goship!"))
	})

	// Run the server
	if err := goship.RunServer(context.Background(), app); err != nil {
		app.Logger().Fatal("Server failed to run", zap.Error(err))
	}
}

