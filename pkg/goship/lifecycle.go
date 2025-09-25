package goship

import (
	"context"
	"fmt"
	"sync"

	"go.uber.org/zap"
)

// Hook is a function that can be registered to run at a specific lifecycle event.
type Hook func(context.Context) error

// Lifecycle manages the application's startup and shutdown hooks.
type Lifecycle struct {
	mu         sync.Mutex
	startHooks []Hook
	stopHooks  []Hook
	logger     *zap.Logger
}

// NewLifecycle creates a new Lifecycle manager.
func NewLifecycle(logger *zap.Logger) *Lifecycle {
	return &Lifecycle{
		logger: logger.Named("lifecycle"),
	}
}

// OnStart registers a function to be executed on application startup.
// Hooks are executed in the order they are registered.
func (l *Lifecycle) OnStart(hook Hook) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.startHooks = append(l.startHooks, hook)
}

// OnStop registers a function to be executed on application shutdown.
// Hooks are executed in the reverse order they were registered.
func (l *Lifecycle) OnStop(hook Hook) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.stopHooks = append(l.stopHooks, hook)
}

// executeStartHooks runs all registered OnStart hooks with a timeout.
func (l *Lifecycle) executeStartHooks(ctx context.Context) error {
	l.logger.Info("Executing start hooks...")
	for _, hook := range l.startHooks {
		if err := hook(ctx); err != nil {
			l.logger.Error("Start hook failed", zap.Error(err))
			return fmt.Errorf("start hook failed: %w", err)
		}
	}
	l.logger.Info("All start hooks executed successfully")
	return nil
}

// executeStopHooks runs all registered OnStop hooks with a timeout.
func (l *Lifecycle) executeStopHooks(ctx context.Context) error {
	l.logger.Info("Executing stop hooks...")
	var firstErr error
	// Execute stop hooks in reverse order of registration.
	for i := len(l.stopHooks) - 1; i >= 0; i-- {
		hook := l.stopHooks[i]
		if err := hook(ctx); err != nil {
			l.logger.Error("Stop hook failed", zap.Error(err))
			if firstErr == nil {
				firstErr = fmt.Errorf("stop hook failed: %w", err)
			}
		}
	}

	if firstErr != nil {
		return firstErr
	}

	l.logger.Info("All stop hooks executed successfully")
	return nil
}

