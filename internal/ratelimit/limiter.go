package ratelimit

import (
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/guilhermeayusso/rateguard/internal/config"
)

type Guard struct {
	store   CounterStore
	limits  config.RateLimitConfig
	clockFn func() time.Time
}

func New(store CounterStore, limits config.RateLimitConfig) *Guard {
	return &Guard{
		store:   store,
		limits: limits,
		clockFn: func() time.Time {
			return time.Now()
		},
	}
}

func clientIP(r *http.Request) string {
	// prefer proxy headers (if any)
	for _, h := range []string{"X-Forwarded-For", "X-Real-IP"} {
		if v := strings.TrimSpace(r.Header.Get(h)); v != "" {
			return strings.TrimSpace(strings.Split(v, ",")[0])
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	return r.RemoteAddr
}

func (g *Guard) keyAndLimit(ip, token string) (key string, limit int) {
	if token != "" {
		return token, g.limits.ByTokenPerSecond
	}
	return ip, g.limits.ByIPPerSecond
}

func (g *Guard) AllowRequest(ip, token string) (bool, error) {
	key, limit := g.keyAndLimit(ip, token)
	return g.store.Allow(key, limit, g.limits.BlockFor)
}

type errBody struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// Middleware enforces the configured rate limits.
// If API_KEY is present, its limit overrides the IP limit.
func (g *Guard) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := clientIP(r)
		token := strings.TrimSpace(r.Header.Get("API_KEY"))

		allowed, err := g.AllowRequest(ip, token)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(errBody{Error: "internal_error", Message: "unexpected rate limit error"})
			return
		}

		if !allowed {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			_ = json.NewEncoder(w).Encode(errBody{
				Error:   "rate_limited",
				Message: "too many requests in a short period; please retry later",
			})
			return
		}

		next.ServeHTTP(w, r)
	})
}
