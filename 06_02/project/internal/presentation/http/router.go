package http

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/itevents/service/internal/presentation/http/handler"
	custommw "github.com/itevents/service/internal/presentation/http/middleware"
)

// Router creates and configures the HTTP router
func Router(
	eventHandler *handler.EventHandler,
	healthHandler *handler.HealthHandler,
	logger *slog.Logger,
	allowedOrigins []string,
) http.Handler {
	r := chi.NewRouter()

	// Middleware stack
	r.Use(middleware.RequestID)
	r.Use(custommw.Recovery(logger))
	r.Use(custommw.Logging(logger))
	r.Use(middleware.Timeout(60 * time.Second))
	r.Use(middleware.Compress(5))

	// CORS configuration
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   allowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-ID"},
		ExposedHeaders:   []string{"Link", "X-Request-ID"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	// Health check routes
	r.Get("/health", healthHandler.Check)
	r.Get("/ready", healthHandler.Ready)
	r.Get("/live", healthHandler.Live)

	// API routes
	r.Route("/api/v1", func(r chi.Router) {
		// Events
		r.Get("/events", eventHandler.GetAllEvents)
		r.Get("/events/{id}", eventHandler.GetEventByID)

		// Tags
		r.Get("/tags", eventHandler.GetAllTags)

		// Countries
		r.Get("/countries", eventHandler.GetAllCountries)
	})

	return r
}
