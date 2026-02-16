package httpapi

import (
	"net/http"
	"time"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"

	"github.com/guilhermeayusso/rateguard/internal/config"
	"github.com/guilhermeayusso/rateguard/internal/httpapi/handler"
	"github.com/guilhermeayusso/rateguard/internal/ratelimit"
)

func NewServer(cfg config.Config, guard *ratelimit.Guard) *http.Server {
	r := chi.NewRouter()

	// Observability / ergonomics
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Logger)

	// Rate limiting
	r.Use(guard.Middleware)

	// Routes
	r.Get("/api/v1/healthz", handler.Healthz())
	r.Get("/api/v1/zipcode/{zipcode}", handler.ZipCode())

	return &http.Server{
		Addr:         cfg.HTTP.Addr(),
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
}
