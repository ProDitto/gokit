package main

import (
	"log"

	"github.com/user/goship/pkg/goship"
	"go.uber.org/zap"
)

func main() {
	// 1. Load Configuration
	cfg, err := goship.LoadConfig(".")
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	// 2. Initialize Logger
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

	// 3. Create App
	app, err := goship.New(goship.Options{
		Config: cfg,
		Logger: logger,
	})
	if err != nil {
		logger.Fatal("failed to create app", zap.Error(err))
	}

	logger.Info("Goship application initialized successfully",
		zap.String("app_name", cfg.App.Name),
		zap.String("env", cfg.App.Env),
	)

	// The server will be started in a future step.
	// For now, the application just initializes and exits.
}
```
