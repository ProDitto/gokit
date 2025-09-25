package goship

import (
	"context"
	"fmt"
	"sync"

	"go.uber.org/zap"
)

// Hook is a function that can be registered to run at a specific lifecycle event.
type Hook func(context.Context) error

// Lifecycle manages the registration and execution of application startup and
// shutdown hooks.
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

// OnStart registers a hook to be executed when the application starts.
// Hooks are executed sequentially in the order they are registered.
func (l *Lifecycle) OnStart(hook Hook) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.startHooks = append(l.startHooks, hook)
}

// OnStop registers a hook to be executed when the application shuts down.
// Hooks are executed sequentially in the reverse order of registration.
func (l *Lifecycle) OnStop(hook Hook) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.stopHooks = append(l.stopHooks, hook)
}

// executeStartHooks runs all registered start hooks. If any hook returns an
// error, execution stops and the error is returned.
func (l *Lifecycle) executeStartHooks(ctx context.Context) error {
	l.logger.Info("Executing start hooks...")
	for i, hook := range l.startHooks {
		l.logger.Info("Executing start hook", zap.Int("index", i)) // Add index log
		if err := hook(ctx); err != nil {
			l.logger.Error("Start hook failed", zap.Int("index", i), zap.Error(err)) // Add index log
			return fmt.Errorf("start hook failed: %w", err) // Keep original error wrapping
		}
	}
	l.logger.Info("All start hooks executed successfully")
	return nil
}

// executeStopHooks runs all registered stop hooks in reverse order. It attempts
// to run all hooks even if some fail, returning the first error encountered.
func (l *Lifecycle) executeStopHooks(ctx context.Context) error {
	l.logger.Info("Executing stop hooks...")
	var firstErr error
	// Execute in reverse order
	for i := len(l.stopHooks) - 1; i >= 0; i-- {
		hook := l.stopHooks[i]
		l.logger.Info("Executing stop hook", zap.Int("index", i)) // Add index log
		if err := hook(ctx); err != nil {
			l.logger.Error("Stop hook failed", zap.Int("index", i), zap.Error(err)) // Add index log
			if firstErr == nil {
				firstErr = fmt.Errorf("stop hook failed: %w", err) // Keep original error wrapping
			}
		}
	}
	if firstErr != nil {
		l.logger.Warn("One or more stop hooks failed") // Keep attempted warn log
		return firstErr
	}
	l.logger.Info("All stop hooks executed successfully")
	return nil
}
