package goship

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// App is the central application container.
type App struct {
	config        *Config
	logger        *zap.Logger
	router        *chi.Mux
	lifecycle     *Lifecycle
	healthChecker *HealthChecker
}

// Options holds the optional dependencies for creating a new App.
type Options struct {
	Config *Config
	Logger *zap.Logger
}

// New creates a new App instance.
func New(opts Options) (*App, error) {
	if opts.Logger == nil {
		logger, err := zap.NewProduction()
		if err != nil {
			return nil, err
		}
		opts.Logger = logger
	}

	app := &App{
		config:        opts.Config,
		logger:        opts.Logger,
		router:        chi.NewRouter(),
		lifecycle:     NewLifecycle(opts.Logger),
		healthChecker: NewHealthChecker(opts.Logger),
	}

	return app, nil
}

// Router returns the application's chi router.
func (a *App) Router() *chi.Mux {
	return a.router
}

// Logger returns the application's zap logger.
func (a *App) Logger() *zap.Logger {
	return a.logger
}

// OnStart registers a function to be executed on application startup.
func (a *App) OnStart(hook Hook) {
	a.lifecycle.OnStart(hook)
}

// OnStop registers a function to be executed on application shutdown.
func (a *App) OnStop(hook Hook) {
	a.lifecycle.OnStop(hook)
}

// RegisterHealth registers a new health check for the readiness probe.
func (a *App) RegisterHealth(name string, check HealthCheckFunc) {
	a.healthChecker.RegisterHealth(name, check)
}

// HealthzHandler returns the HTTP handler for the liveness probe (/healthz).
func (a *App) HealthzHandler() http.HandlerFunc {
	return a.healthChecker.healthzHandler()
}

// ReadyzHandler returns the HTTP handler for the readiness probe (/readyz).
func (a *App) ReadyzHandler() http.HandlerFunc {
	return a.healthChecker.readyzHandler()
}
