package goship

import (
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// App is the central application container.
type App struct {
	config *Config
	logger *zap.Logger
	router *chi.Mux
}

// Options holds the optional parameters for creating a new App.
type Options struct {
	Config *Config
	Logger *zap.Logger
}

// New creates a new Goship application instance.
func New(opts Options) (*App, error) {
	logger := opts.Logger
	if logger == nil {
		var err error
		// Default to production logger
		logger, err = zap.NewProduction()
		if err != nil {
			return nil, err
		}
	}

	app := &App{
		config: opts.Config,
		logger: logger,
		router: chi.NewRouter(),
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

