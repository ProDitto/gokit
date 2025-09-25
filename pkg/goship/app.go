package goship

import (
	"context"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// App is the central application container.
type App struct {
	config    *Config
	logger    *zap.Logger
	router    *chi.Mux
	lifecycle *Lifecycle
}

// Options for creating a new App.
type Options struct {
	Config *Config
	Logger *zap.Logger
}

// New creates a new App instance.
func New(opts Options) (*App, error) {
	var logger *zap.Logger
	if opts.Logger != nil {
		logger = opts.Logger
	} else {
		// Default to a production logger if none is provided.
		prodLogger, err := zap.NewProduction()
		if err != nil {
			return nil, err
		}
		logger = prodLogger
	}

	app := &App{
		config:    opts.Config,
		logger:    logger,
		router:    chi.NewRouter(),
		lifecycle: NewLifecycle(logger),
	}

	return app, nil
}

// Router returns the chi router.
func (a *App) Router() *chi.Mux {
	return a.router
}

// Logger returns the zap logger.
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

