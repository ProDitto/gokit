package goship

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
)

func TestMountPprof_Disabled(t *testing.T) {
	router := chi.NewRouter()
	MountPprof(router, PprofOptions{Enabled: false})

	req := httptest.NewRequest("GET", "/debug/pprof/", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusNotFound, rr.Code)
}

func TestMountPprof_NoProtection(t *testing.T) {
	router := chi.NewRouter()
	MountPprof(router, PprofOptions{Enabled: true})

	req := httptest.NewRequest("GET", "/debug/pprof/", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
}

func TestMountPprof_BasicAuth(t *testing.T) {
	router := chi.NewRouter()
	opts := PprofOptions{
		Enabled: true,
		Protection: PprofProtectionOptions{
			BasicAuth: map[string]string{"admin": "password"},
		},
	}
	MountPprof(router, opts)

	// Test without credentials
	req := httptest.NewRequest("GET", "/debug/pprof/", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusUnauthorized, rr.Code)

	// Test with wrong credentials
	req.SetBasicAuth("admin", "wrong")
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusUnauthorized, rr.Code)

	// Test with correct credentials
	req.SetBasicAuth("admin", "password")
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusOK, rr.Code)
}

func TestMountPprof_APIKey(t *testing.T) {
	router := chi.NewRouter()
	opts := PprofOptions{
		Enabled: true,
		Protection: PprofProtectionOptions{
			APIKey: "my-secret-key",
		},
	}
	MountPprof(router, opts)

	// Test without API key
	req := httptest.NewRequest("GET", "/debug/pprof/", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusUnauthorized, rr.Code)

	// Test with wrong API key
	req.Header.Set("X-API-Key", "wrong-key")
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusUnauthorized, rr.Code)

	// Test with correct API key
	req.Header.Set("X-API-Key", "my-secret-key")
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusOK, rr.Code)
}

func TestMountPprof_IPWhitelist(t *testing.T) {
	router := chi.NewRouter()
	opts := PprofOptions{
		Enabled: true,
		Protection: PprofProtectionOptions{
			IPWhitelist: []string{"192.0.2.1", "2001:db8::1"},
		},
	}
	MountPprof(router, opts)

	// Test with disallowed IP
	req := httptest.NewRequest("GET", "/debug/pprof/", nil)
	req.RemoteAddr = "198.51.100.1:12345"
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusForbidden, rr.Code)

	// Test with allowed IPv4
	req.RemoteAddr = "192.0.2.1:12345"
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusOK, rr.Code)

	// Test with allowed IPv6
	req.RemoteAddr = "[2001:db8::1]:12345"
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusOK, rr.Code)
}

func TestMountPprof_MultipleProtections(t *testing.T) {
	router := chi.NewRouter()
	opts := PprofOptions{
		Enabled: true,
		Protection: PprofProtectionOptions{
			BasicAuth:   map[string]string{"admin": "password"},
			IPWhitelist: []string{"192.0.2.1"},
		},
	}
	MountPprof(router, opts)

	// Test with correct IP but no auth
	req := httptest.NewRequest("GET", "/debug/pprof/", nil)
	req.RemoteAddr = "192.0.2.1:12345"
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusUnauthorized, rr.Code)

	// Test with correct auth but wrong IP
	req = httptest.NewRequest("GET", "/debug/pprof/", nil)
	req.RemoteAddr = "198.51.100.1:12345"
	req.SetBasicAuth("admin", "password")
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusForbidden, rr.Code)

	// Test with both correct
	req = httptest.NewRequest("GET", "/debug/pprof/", nil)
	req.RemoteAddr = "192.0.2.1:12345"
	req.SetBasicAuth("admin", "password")
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusOK, rr.Code)
}

