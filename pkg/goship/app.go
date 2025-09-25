package goship

import (
	"context"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// App is the central container for the application. It holds references to all
// core components like the router, logger, and lifecycle manager.
type App struct {
	config        *Config
	logger        *zap.Logger
	router        *chi.Mux
	lifecycle     *Lifecycle
	healthChecker *HealthChecker
}

// Options provides a way to inject dependencies into a new App instance.
type Options struct {
	Config *Config
	Logger *zap.Logger
}

// New creates and initializes a new App instance.
// It sets up a default production logger if none is provided and initializes
// the router, lifecycle manager, and health checker.
func New(opts Options) (*App, error) {
	if opts.Config == nil {
		return nil, fmt.Errorf("config is required")
	}

	logger := opts.Logger
	if logger == nil {
		prodLogger, err := zap.NewProduction()
		if err != nil {
			return nil, fmt.Errorf("failed to create default logger: %w", err)
		}
		logger = prodLogger
	}

	app := &App{
		config:        opts.Config,
		logger:        logger,
		router:        chi.NewRouter(),
		lifecycle:     NewLifecycle(logger),
		healthChecker: NewHealthChecker(logger),
	}

	return app, nil
}

// Router returns the application's chi.Mux HTTP router.
func (a *App) Router() *chi.Mux {
	return a.router
}

// Logger returns the application's zap.Logger.
func (a *App) Logger() *zap.Logger {
	return a.logger
}

// OnStart registers a Hook function to be executed during application startup.
// Hooks are executed in the order they are registered.
func (a *App) OnStart(hook Hook) {
	a.lifecycle.OnStart(hook)
}

// OnStop registers a Hook function to be executed during application shutdown.
// Hooks are executed in the reverse order of registration.
func (a *App) OnStop(hook Hook) {
	a.lifecycle.OnStop(hook)
}

// RegisterHealth registers a new health check function with a given name.
// These checks are executed by the readiness probe.
func (a *App) RegisterHealth(name string, check HealthCheckFunc) {
	a.healthChecker.RegisterHealth(name, check)
}

// HealthzHandler returns the HTTP handler for the liveness probe (/healthz).
// This handler always returns HTTP 200 OK to indicate the process is running.
func (a *App) HealthzHandler() http.HandlerFunc {
	return a.healthChecker.healthzHandler()
}

// ReadyzHandler returns the HTTP handler for the readiness probe (/readyz).
// This handler executes all registered health checks to determine if the
// application is ready to serve traffic.
func (a *App) ReadyzHandler() http.HandlerFunc {
	return a.healthChecker.readyzHandler()
}
