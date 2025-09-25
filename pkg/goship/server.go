package goship

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
)

// RunServer starts the HTTP server, manages lifecycle hooks, and handles graceful shutdown.
func RunServer(ctx context.Context, app *App) error {
	// Create a context that listens for the interrupt signal from the OS.
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Execute OnStart hooks
	startCtx, cancelStart := context.WithTimeout(ctx, app.config.Server.ShutdownTimeout)
	defer cancelStart()
	if err := app.lifecycle.executeStartHooks(startCtx); err != nil {
		return fmt.Errorf("failed to execute start hooks: %w", err)
	}

	// Setup the HTTP server
	srv := &http.Server{
		Addr:         ":" + app.config.Server.Port,
		Handler:      app.router,
		ReadTimeout:  app.config.Server.ReadTimeout,
		WriteTimeout: app.config.Server.WriteTimeout,
		IdleTimeout:  app.config.Server.IdleTimeout,
	}

	// Run the server in a separate goroutine so that it doesn't block.
	serverErr := make(chan error, 1)
	go func() {
		app.logger.Info("Starting server", zap.String("address", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	// Wait for shutdown signal or server error
	select {
	case err := <-serverErr:
		return fmt.Errorf("server error: %w", err)
	case <-ctx.Done():
		app.logger.Info("Shutdown signal received, starting graceful shutdown...")
	}

	// Create a context for the shutdown process.
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), app.config.Server.ShutdownTimeout)
	defer cancelShutdown()

	// Attempt to gracefully shut down the server.
	if err := srv.Shutdown(shutdownCtx); err != nil {
		app.logger.Error("Server shutdown failed", zap.Error(err))
	} else {
		app.logger.Info("Server shutdown complete")
	}

	// Execute OnStop hooks
	stopCtx, cancelStop := context.WithTimeout(context.Background(), app.config.Server.ShutdownTimeout)
	defer cancelStop()
	if err := app.lifecycle.executeStopHooks(stopCtx); err != nil {
		app.logger.Error("Failed to execute stop hooks cleanly", zap.Error(err))
		return err
	}

	app.logger.Info("Application shutdown finished")
	return nil
}
```
