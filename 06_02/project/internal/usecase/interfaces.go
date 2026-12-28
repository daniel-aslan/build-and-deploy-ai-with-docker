package usecase

import (
	"context"
	"time"

	"github.com/itevents/service/internal/domain"
)

// EventRepository defines methods for event data access
type EventRepository interface {
	FetchAll(ctx context.Context) ([]domain.Event, error)
	FetchByID(ctx context.Context, id string) (*domain.Event, error)
	Search(ctx context.Context, filter domain.Filter) ([]domain.Event, error)
}

// Cache defines caching operations
type Cache interface {
	Get(key string) (interface{}, bool)
	Set(key string, value interface{}, ttl time.Duration)
	Delete(key string)
	Clear()
}

// Logger defines logging operations
type Logger interface {
	Debug(msg string, args ...interface{})
	Info(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
	Error(msg string, args ...interface{})
}
