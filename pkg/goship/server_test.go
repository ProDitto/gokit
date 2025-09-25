package goship

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestRunServer_LifecycleHooks(t *testing.T) {
	cfg := &Config{
		Server: ServerConfig{
			Port:            "0", // Use random port
			ShutdownTimeout: 1 * time.Second,
		},
	}
	app, err := New(Options{Config: cfg, Logger: zap.NewNop()})
	require.NoError(t, err)

	var startCalled, stopCalled bool
	var mu sync.Mutex

	app.OnStart(func(ctx context.Context) error {
		mu.Lock()
		defer mu.Unlock()
		startCalled = true
		return nil
	})

	app.OnStop(func(ctx context.Context) error {
		mu.Lock()
		defer mu.Unlock()
		stopCalled = true
		return nil
	})

	ctx, cancel := context.WithCancel(context.Background())
	serverErr := make(chan error, 1)

	go func() {
		serverErr <- RunServer(ctx, app)
	}()

	// Give server time to start
	time.Sleep(100 * time.Millisecond)

	// Cancel context to trigger shutdown
	cancel()

	// Wait for server to stop
	select {
	case err := <-serverErr:
		require.NoError(t, err, "RunServer should exit cleanly")
	case <-time.After(2 * time.Second):
		t.Fatal("server did not shut down in time")
	}

	mu.Lock()
	defer mu.Unlock()
	assert.True(t, startCalled, "OnStart hook should have been called")
	assert.True(t, stopCalled, "OnStop hook should have been called")
}

func TestRunServer_StartHookFailure(t *testing.T) {
	app, err := New(Options{Logger: zap.NewNop()})
	require.NoError(t, err)

	expectedErr := errors.New("start hook failed")
	app.OnStart(func(ctx context.Context) error {
		return expectedErr
	})

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err = RunServer(ctx, app)
	require.Error(t, err)
	assert.Contains(t, err.Error(), expectedErr.Error())
}

func TestRunServer_SignalHandling(t *testing.T) {
	// This test is conceptual and hard to automate perfectly without
	// running a separate process. We simulate it by canceling the context,
	// which is what the signal handler does.
	cfg := &Config{
		Server: ServerConfig{
			Port:            "0",
			ShutdownTimeout: 1 * time.Second,
		},
	}
	app, err := New(Options{Config: cfg, Logger: zap.NewNop()})
	require.NoError(t, err)

	var stopCalled bool
	app.OnStop(func(ctx context.Context) error {
		stopCalled = true
		return nil
	})

	ctx, cancel := context.WithCancel(context.Background())
	serverErr := make(chan error, 1)

	go func() {
		// In a real scenario, this would be triggered by the OS
		// We simulate it here.
		go func() {
			time.Sleep(100 * time.Millisecond)
			// The signal handler would call cancel()
			cancel()
		}()
		serverErr <- RunServer(ctx, app)
	}()

	select {
	case err := <-serverErr:
		require.NoError(t, err)
		assert.True(t, stopCalled)
	case <-time.After(2 * time.Second):
		t.Fatal("server did not shut down on signal simulation")
	}
}
```
