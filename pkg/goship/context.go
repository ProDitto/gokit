package goship

import (
	"context"
	"go.uber.org/zap"
)

// contextKey is a private type to prevent collisions with other packages' context keys.
type contextKey string

const (
	loggerKey    = contextKey("logger")
	claimsKey    = contextKey("claims")
	requestIDKey = contextKey("requestID")
)

// ContextWithLogger returns a new context with the provided logger.
func ContextWithLogger(ctx context.Context, logger *zap.Logger) context.Context {
	return context.WithValue(ctx, loggerKey, logger)
}

// LoggerFromContext retrieves the logger from the context.
// If no logger is found, it returns a new Nop logger.
func LoggerFromContext(ctx context.Context) *zap.Logger {
	if logger, ok := ctx.Value(loggerKey).(*zap.Logger); ok {
		return logger
	}
	return zap.NewNop()
}

// ContextWithClaims returns a new context with the provided claims.
// The claims type is generic (map) for now, to be replaced with a specific struct later.
func ContextWithClaims(ctx context.Context, claims map[string]interface{}) context.Context {
	return context.WithValue(ctx, claimsKey, claims)
}

// ClaimsFromContext retrieves the claims from the context.
// It returns nil if no claims are found.
func ClaimsFromContext(ctx context.Context) map[string]interface{} {
	claims, ok := ctx.Value(claimsKey).(map[string]interface{})
	if !ok {
		return nil
	}
	return claims
}

// ContextWithRequestID returns a new context with the provided request ID.
func ContextWithRequestID(ctx context.Context, reqID string) context.Context {
	return context.WithValue(ctx, requestIDKey, reqID)
}

// RequestIDFromContext retrieves the request ID from the context.
func RequestIDFromContext(ctx context.Context) string {
	if reqID, ok := ctx.Value(requestIDKey).(string); ok {
		return reqID
	}
	return ""
}

