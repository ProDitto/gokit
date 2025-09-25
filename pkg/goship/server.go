package goship

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
)

// RunServer orchestrates the application's runtime. It starts the HTTP server,
// executes lifecycle hooks, and manages graceful shutdown on OS signals.
func RunServer(ctx context.Context, app *App) error {
	logger := app.Logger()
	cfg := app.config

	// Create a context that listens for OS signals for graceful shutdown.
	signalCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM) // Use os.Interrupt
	defer stop()

	// Execute startup hooks
	startCtx, cancelStart := context.WithTimeout(signalCtx, cfg.Server.ShutdownTimeout) // Use config timeout
	defer cancelStart()
	if err := app.lifecycle.executeStartHooks(startCtx); err != nil {
		return fmt.Errorf("failed during startup hooks: %w", err)
	}

	// Set up the HTTP server
	server := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      app.Router(),
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	// Run the server in a separate goroutine
	serverErr := make(chan error, 1)
	go func() {
		logger.Info("Starting server", zap.String("port", cfg.Server.Port))
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
		close(serverErr) // Close channel as in attempted
	}()

	// Wait for a shutdown signal or a server error
	select {
	case err := <-serverErr:
		if err != nil { // More robust check as in attempted
			logger.Error("Server failed to start", zap.Error(err))
			return err
		}
	case <-signalCtx.Done():
		logger.Info("Shutdown signal received, starting graceful shutdown...")
	}

	// Perform graceful shutdown
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancelShutdown()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("Server graceful shutdown failed", zap.Error(err))
	} else {
		logger.Info("Server shutdown complete")
	}

	// Execute shutdown hooks
	stopCtx, cancelStop := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout) // Use config timeout
	defer cancelStop()
	if err := app.lifecycle.executeStopHooks(stopCtx); err != nil {
		// Log the error but don't fail the entire process, as shutdown is already in progress.
		logger.Error("Failed during shutdown hooks", zap.Error(err)) // Adopt attempted error handling
	}

	logger.Info("Application shutdown finished")
	return nil
}
