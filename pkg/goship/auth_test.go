package goship

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewJwtManagerHS(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		tm, err := NewJwtManagerHS("secret", time.Hour)
		assert.NoError(t, err)
		assert.NotNil(t, tm)
	})

	t.Run("empty secret", func(t *testing.T) {
		tm, err := NewJwtManagerHS("", time.Hour)
		assert.Error(t, err)
		assert.Nil(t, tm)
	})
}

func TestJwtManagerHS_GenerateAndParse(t *testing.T) {
	tm, err := NewJwtManagerHS("my-super-secret-key", time.Minute*15)
	require.NoError(t, err)

	t.Run("valid token roundtrip", func(t *testing.T) {
		claims := map[string]interface{}{
			"user_id": "123",
			"role":    "admin",
		}

		tokenString, err := tm.Generate(claims)
		require.NoError(t, err)
		assert.NotEmpty(t, tokenString)

		parsedClaims, err := tm.Parse(tokenString)
		require.NoError(t, err)
		assert.Equal(t, "123", parsedClaims["user_id"])
		assert.Equal(t, "admin", parsedClaims["role"])
		assert.Contains(t, parsedClaims, "exp")
		assert.Contains(t, parsedClaims, "iat")
	})

	t.Run("expired token", func(t *testing.T) {
		expiredManager, err := NewJwtManagerHS("secret", -time.Minute)
		require.NoError(t, err)

		tokenString, err := expiredManager.Generate(map[string]interface{}{"user_id": "123"})
		require.NoError(t, err)

		_, err = tm.Parse(tokenString)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "token is expired")
	})

	t.Run("invalid signature", func(t *testing.T) {
		otherManager, err := NewJwtManagerHS("different-secret", time.Minute)
		require.NoError(t, err)

		tokenString, err := otherManager.Generate(map[string]interface{}{"user_id": "123"})
		require.NoError(t, err)

		_, err = tm.Parse(tokenString)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "signature is invalid")
	})
}

func TestJwtManagerHS_AuthMiddleware(t *testing.T) {
	tm, err := NewJwtManagerHS("secret-for-middleware", time.Minute)
	require.NoError(t, err)

	// A simple handler that checks for claims in context
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims := ClaimsFromContext(r.Context())
		if claims == nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte("claims not found"))
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(claims)
	})

	middleware := tm.AuthMiddleware()
	server := httptest.NewServer(middleware(testHandler))
	defer server.Close()

	t.Run("valid token", func(t *testing.T) {
		claims := map[string]interface{}{"user_id": "test-user"}
		token, err := tm.Generate(claims)
		require.NoError(t, err)

		req, _ := http.NewRequest("GET", server.URL, nil)
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var respClaims map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&respClaims)
		require.NoError(t, err)
		assert.Equal(t, "test-user", respClaims["user_id"])
	})

	t.Run("no auth header", func(t *testing.T) {
		req, _ := http.NewRequest("GET", server.URL, nil)
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("malformed auth header", func(t *testing.T) {
		req, _ := http.NewRequest("GET", server.URL, nil)
		req.Header.Set("Authorization", "BearerToken") // Missing space
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("invalid token", func(t *testing.T) {
		req, _ := http.NewRequest("GET", server.URL, nil)
		req.Header.Set("Authorization", "Bearer invalid-token-string")
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})
}

