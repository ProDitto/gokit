package goship

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// TokenManager defines the interface for JWT operations.
type TokenManager interface {
	Generate(claims map[string]interface{}) (string, error)
	Parse(tokenString string) (map[string]interface{}, error)
	AuthMiddleware() func(http.Handler) http.Handler
}

// jwtManagerHS implements TokenManager using HS256 algorithm.
type jwtManagerHS struct {
	secret []byte
	ttl    time.Duration
}

// NewJwtManagerHS creates a new JWT manager with HS256 signing.
func NewJwtManagerHS(secret string, ttl time.Duration) (TokenManager, error) {
	if secret == "" {
		return nil, errors.New("jwt secret cannot be empty")
	}
	return &jwtManagerHS{
		secret: []byte(secret),
		ttl:    ttl,
	}, nil
}

// Generate creates a new JWT token with the given claims.
func (m *jwtManagerHS) Generate(claims map[string]interface{}) (string, error) {
	token := jwt.New(jwt.SigningMethodHS256)

	// Set claims
	jwtClaims := token.Claims.(jwt.MapClaims)
	for key, value := range claims {
		jwtClaims[key] = value
	}

	// Set standard claims
	now := time.Now()
	jwtClaims["iat"] = now.Unix()
	jwtClaims["exp"] = now.Add(m.ttl).Unix()

	// Sign the token
	return token.SignedString(m.secret)
}

// Parse validates and parses a JWT token string.
func (m *jwtManagerHS) Parse(tokenString string) (map[string]interface{}, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return m.secret, nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}

// AuthMiddleware returns a middleware that protects routes.
func (m *jwtManagerHS) AuthMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				writeJSONError(w, http.StatusUnauthorized, "authorization header required")
				return
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
				writeJSONError(w, http.StatusUnauthorized, "invalid authorization header format")
				return
			}

			tokenString := parts[1]
			claims, err := m.Parse(tokenString)
			if err != nil {
				writeJSONError(w, http.StatusUnauthorized, fmt.Sprintf("invalid token: %v", err))
				return
			}

			ctx := ContextWithClaims(r.Context(), claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// writeJSONError is a helper to write a standard JSON error response.
func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

