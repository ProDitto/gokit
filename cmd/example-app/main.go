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
	"go.uber.org/zap/zapcore" // Keep for detailed dev logger config
)

func main() {
	// 1. Load configuration from file and environment variables
	cfg, err := goship.LoadConfig(".")
	if err != nil {
		// Use a plain logger here since the app logger isn't initialized yet
		panic(fmt.Sprintf("failed to load config: %v", err)) // Use panic as in attempted
	}

	// 2. Set up a structured logger
	var logger *zap.Logger
	if cfg.App.Env == "development" {
		config := zap.NewDevelopmentConfig() // Keep original detailed dev logger config
		config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		logger, _ = config.Build()
	} else {
		logger, _ = zap.NewProduction()
	}
	defer logger.Sync() // Flushes buffer, if any

	// 3. Create the Goship App container
	app, err := goship.New(goship.Options{Config: cfg, Logger: logger})
	if err != nil {
		logger.Fatal("failed to create app", zap.Error(err))
	}

	// 4. Register application lifecycle hooks
	app.OnStart(func(ctx context.Context) error {
		logger.Info("Executing OnStart hook: connecting to database...")
		time.Sleep(100 * time.Millisecond) // Keep original simulation
		logger.Info("Database connection established.")
		return nil
	})
	app.OnStop(func(ctx context.Context) error {
		logger.Info("Executing OnStop hook: closing database connection...")
		time.Sleep(100 * time.Millisecond) // Keep original simulation
		logger.Info("Database connection closed.")
		return nil
	})

	// 5. Set up JWT authentication manager
	tokenManager, err := goship.NewJwtManagerHS(cfg.JWT.Secret, cfg.JWT.TTL)
	if err != nil {
		logger.Fatal("failed to create token manager", zap.Error(err))
	}

	// 6. Register core HTTP middleware
	router := app.Router()
	router.Use(goship.RequestID)
	router.Use(goship.WithRequestLogger(logger)) // Use 'logger' variable
	router.Use(goship.Recoverer)

	// 7. Set up observability tools (Metrics and Pprof)
	if cfg.Metrics.Enabled {
		goship.RegisterPrometheus(router, cfg.App.Name)
		app.Logger().Info("Prometheus metrics enabled", zap.String("path", "/metrics")) // Keep original log
	}
	goship.MountPprof(router, goship.PprofOptions{
		Enabled: cfg.Pprof.Enabled,
		Protection: goship.PprofProtectionOptions{
			BasicAuth:   cfg.Pprof.Protection.BasicAuth,
			APIKey:      cfg.Pprof.Protection.APIKey,
			IPWhitelist: cfg.Pprof.Protection.IPWhitelist,
		},
	})

	// 8. Define application routes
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

	// A group of routes protected by JWT authentication
	router.Route("/api", func(r chi.Router) {
		r.Use(tokenManager.AuthMiddleware())
		r.Get("/me", func(w http.ResponseWriter, r *http.Request) {
			// Extract claims injected by the middleware
			claims := goship.ClaimsFromContext(r.Context())
			userID, _ := claims["user_id"].(string)
			w.Header().Set("Content-Type", "application/json") // Ensure JSON content type
			fmt.Fprintf(w, `{"message":"Welcome user %s"}`, userID) // Use attempted simpler response
		})
	})

	// 9. Register health and readiness checks
	app.RegisterHealth("database", func(ctx context.Context) error { return nil }) // Simulates a healthy check
	app.RegisterHealth("redis", func(ctx context.Context) error { return errors.New("connection failed") }) // Simulates a failing check
	router.Get("/healthz", app.HealthzHandler())
	router.Get("/readyz", app.ReadyzHandler())

	// 10. Run the server and listen for shutdown signals
	logger.Info("Starting server", zap.String("port", cfg.Server.Port)) // Keep original log
	if err := goship.RunServer(context.Background(), app); err != nil { // Use context.Background()
		logger.Fatal("server failed", zap.Error(err))
	}
	// Removed redundant "Server shut down gracefully" log as RunServer already logs it.
}
