package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/user/goship"
	"go.uber.org/zap"
)

func main() {
	// 1. Load configuration
	cfg, err := goship.LoadConfig(".")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// 2. Initialize logger
	var logger *zap.Logger
	if cfg.App.Env == "development" {
		logger, err = zap.NewDevelopment()
	} else {
		logger, err = zap.NewProduction()
	}
	if err != nil {
		log.Fatalf("failed to create logger: %v", err)
	}
	defer logger.Sync()

	// 3. Create a new Goship app
	app, err := goship.New(goship.Options{
		Config: cfg,
		Logger: logger,
	})
	if err != nil {
		logger.Fatal("failed to create app", zap.Error(err))
	}

	// 4. Register lifecycle hooks
	app.OnStart(func(ctx context.Context) error {
		logger.Info("Executing OnStart hook: connecting to services...")
		// Simulate a delay
		time.Sleep(100 * time.Millisecond)
		logger.Info("OnStart hook completed.")
		return nil
	})

	app.OnStop(func(ctx context.Context) error {
		logger.Info("Executing OnStop hook: disconnecting from services...")
		// Simulate a delay
		time.Sleep(100 * time.Millisecond)
		logger.Info("OnStop hook completed.")
		return nil
	})

	// 5. Setup middleware
	app.Router().Use(goship.RequestID)
	app.Router().Use(goship.WithRequestLogger(app.Logger()))
	app.Router().Use(goship.Recoverer)

	// 6. Setup routes
	app.Router().Get("/", func(w http.ResponseWriter, r *http.Request) {
		// Use the request-scoped logger from the context
		reqLogger := goship.LoggerFromContext(r.Context())
		reqLogger.Info("Handling request for /")
		fmt.Fprintf(w, "Welcome to Goship! App: %s, Env: %s", cfg.App.Name, cfg.App.Env)
	})

	// 7. Run the server
	if err := goship.RunServer(context.Background(), app); err != nil {
		logger.Fatal("server failed", zap.Error(err))
	}
}

