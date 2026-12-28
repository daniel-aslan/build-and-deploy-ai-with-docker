package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/itevents/service/internal/infrastructure/api"
	"github.com/itevents/service/internal/infrastructure/cache"
	"github.com/itevents/service/internal/infrastructure/config"
	"github.com/itevents/service/internal/pkg/logger"
	httpHandler "github.com/itevents/service/internal/presentation/http"
	"github.com/itevents/service/internal/presentation/http/handler"
	"github.com/itevents/service/internal/usecase"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	// Initialize logger
	log := logger.New(cfg.Logging.Level, cfg.Logging.Format)
	log.Info("starting IT Events Service",
		"port", cfg.Server.Port,
		"log_level", cfg.Logging.Level,
	)

	// Initialize dependencies
	memCache := cache.NewMemoryCache()
	log.Info("cache initialized")

	devEventsClient := api.NewDevEventsClient(
		cfg.API.DevEventsURL,
		cfg.API.Timeout,
		cfg.API.MaxRetries,
	)
	log.Info("dev.events client initialized", "url", cfg.API.DevEventsURL)

	// Initialize use cases
	eventService := usecase.NewEventService(devEventsClient, memCache, log)
	log.Info("event service initialized")

	// Initialize handlers
	eventHandler := handler.NewEventHandler(eventService)
	healthHandler := handler.NewHealthHandler()

	// Create router
	router := httpHandler.Router(
		eventHandler,
		healthHandler,
		log.SlogLogger(),
		cfg.Security.AllowedOrigins,
	)

	// Create HTTP server
	server := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	// Start server in a goroutine
	serverErrors := make(chan error, 1)
	go func() {
		log.Info("server starting", "address", server.Addr)
		serverErrors <- server.ListenAndServe()
	}()

	// Wait for interrupt signal or server error
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		log.Error("server error", "error", err)
		os.Exit(1)

	case sig := <-shutdown:
		log.Info("shutdown signal received", "signal", sig)

		// Create context with timeout for shutdown
		ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
		defer cancel()

		// Attempt graceful shutdown
		if err := server.Shutdown(ctx); err != nil {
			log.Error("graceful shutdown failed", "error", err)
			if err := server.Close(); err != nil {
				log.Error("server close failed", "error", err)
			}
		}

		log.Info("server stopped gracefully")
	}
}
