package goship

import (
	"net"
	"net/http"
	"net/http/pprof"

	"github.com/go-chi/chi/v5"
)

// PprofProtectionOptions defines the security mechanisms for the pprof endpoints.
type PprofProtectionOptions struct {
	BasicAuth   map[string]string
	APIKey      string
	IPWhitelist []string
}

// PprofOptions configures the pprof debugging endpoints.
type PprofOptions struct {
	Enabled    bool
	Protection PprofProtectionOptions
}

// MountPprof mounts the pprof handlers onto the given router with optional protection.
// It mounts the handlers under the "/debug/pprof" path.
func MountPprof(router *chi.Mux, opts PprofOptions) {
	if !opts.Enabled {
		return
	}

	pprofRouter := chi.NewRouter()

	// Apply protection middleware
	if len(opts.Protection.IPWhitelist) > 0 {
		pprofRouter.Use(ipWhitelistMiddleware(opts.Protection.IPWhitelist))
	}
	if opts.Protection.APIKey != "" {
		pprofRouter.Use(apiKeyMiddleware(opts.Protection.APIKey))
	}
	if len(opts.Protection.BasicAuth) > 0 {
		pprofRouter.Use(basicAuthMiddleware(opts.Protection.BasicAuth))
	}

	// Mount standard pprof handlers
	pprofRouter.HandleFunc("/", pprof.Index)
	pprofRouter.HandleFunc("/cmdline", pprof.Cmdline)
	pprofRouter.HandleFunc("/profile", pprof.Profile)
	pprofRouter.HandleFunc("/symbol", pprof.Symbol)
	pprofRouter.HandleFunc("/trace", pprof.Trace)
	pprofRouter.Handle("/allocs", pprof.Handler("allocs"))
	pprofRouter.Handle("/block", pprof.Handler("block"))
	pprofRouter.Handle("/goroutine", pprof.Handler("goroutine"))
	pprofRouter.Handle("/heap", pprof.Handler("heap"))
	pprofRouter.Handle("/mutex", pprof.Handler("mutex"))
	pprofRouter.Handle("/threadcreate", pprof.Handler("threadcreate"))

	router.Mount("/debug/pprof", pprofRouter)
}

func ipWhitelistMiddleware(whitelist []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			clientIP, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				// If splitting fails, use RemoteAddr directly (might be just IP)
				clientIP = r.RemoteAddr
			}

			for _, ip := range whitelist {
				if ip == clientIP {
					next.ServeHTTP(w, r)
					return
				}
			}
			http.Error(w, "Forbidden", http.StatusForbidden)
		})
	}
}

func apiKeyMiddleware(apiKey string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-API-Key") == apiKey {
				next.ServeHTTP(w, r)
				return
			}
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
		})
	}
}

func basicAuthMiddleware(credentials map[string]string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, pass, ok := r.BasicAuth()
			if ok {
				if expectedPass, userExists := credentials[user]; userExists && pass == expectedPass {
					next.ServeHTTP(w, r)
					return
				}
			}
			w.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
		})
	}
}
```
