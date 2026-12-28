package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/itevents/service/internal/domain"
)

const (
	cacheTTL            = 1 * time.Hour
	allEventsCacheKey   = "all_events"
	eventByIDCacheKey   = "event_by_id:"
	searchResultsPrefix = "search:"
)

// EventService handles event-related business logic
type EventService struct {
	repo   EventRepository
	cache  Cache
	logger Logger
}

// NewEventService creates a new EventService
func NewEventService(repo EventRepository, cache Cache, logger Logger) *EventService {
	return &EventService{
		repo:   repo,
		cache:  cache,
		logger: logger,
	}
}

// FetchAllEvents retrieves all events with caching
func (s *EventService) FetchAllEvents(ctx context.Context) ([]domain.Event, error) {
	s.logger.Info("fetching all events")

	// Try cache first
	if cached, found := s.cache.Get(allEventsCacheKey); found {
		s.logger.Info("returning cached events", "count", len(cached.([]domain.Event)))
		return cached.([]domain.Event), nil
	}

	// Fetch from repository
	events, err := s.repo.FetchAll(ctx)
	if err != nil {
		s.logger.Error("failed to fetch events", "error", err)
		return nil, fmt.Errorf("failed to fetch events: %w", err)
	}

	// Cache the results
	s.cache.Set(allEventsCacheKey, events, cacheTTL)
	s.logger.Info("fetched and cached events", "count", len(events))

	return events, nil
}

// FetchEventByID retrieves a specific event by ID with caching
func (s *EventService) FetchEventByID(ctx context.Context, id string) (*domain.Event, error) {
	s.logger.Info("fetching event by ID", "id", id)

	cacheKey := eventByIDCacheKey + id

	// Try cache first
	if cached, found := s.cache.Get(cacheKey); found {
		s.logger.Info("returning cached event", "id", id)
		return cached.(*domain.Event), nil
	}

	// Fetch from repository
	event, err := s.repo.FetchByID(ctx, id)
	if err != nil {
		s.logger.Error("failed to fetch event", "id", id, "error", err)
		return nil, fmt.Errorf("failed to fetch event: %w", err)
	}

	if event == nil {
		s.logger.Warn("event not found", "id", id)
		return nil, domain.ErrNotFound
	}

	// Cache the result
	s.cache.Set(cacheKey, event, cacheTTL)
	s.logger.Info("fetched and cached event", "id", id)

	return event, nil
}

// SearchEvents searches and filters events
func (s *EventService) SearchEvents(ctx context.Context, filter domain.Filter) ([]domain.Event, error) {
	s.logger.Info("searching events", "filter", filter)

	// Validate filter
	if err := filter.Validate(); err != nil {
		s.logger.Warn("invalid filter", "error", err)
		return nil, fmt.Errorf("invalid filter: %w", err)
	}

	// Generate cache key based on filter
	cacheKey := s.generateSearchCacheKey(filter)

	// Try cache first
	if cached, found := s.cache.Get(cacheKey); found {
		s.logger.Info("returning cached search results", "count", len(cached.([]domain.Event)))
		return cached.([]domain.Event), nil
	}

	// Fetch all events
	allEvents, err := s.FetchAllEvents(ctx)
	if err != nil {
		return nil, err
	}

	// Apply filters
	filtered := s.applyFilters(allEvents, filter)

	// Apply pagination
	result := s.applyPagination(filtered, filter.Offset, filter.Limit)

	// Cache the results
	s.cache.Set(cacheKey, result, cacheTTL)
	s.logger.Info("search completed", "total", len(allEvents), "filtered", len(filtered), "returned", len(result))

	return result, nil
}

// GetAllTags returns all unique tags from all events
func (s *EventService) GetAllTags(ctx context.Context) ([]string, error) {
	s.logger.Info("fetching all tags")

	events, err := s.FetchAllEvents(ctx)
	if err != nil {
		return nil, err
	}

	tagSet := make(map[string]bool)
	for _, event := range events {
		for _, tag := range event.Tags {
			tagSet[tag] = true
		}
	}

	tags := make([]string, 0, len(tagSet))
	for tag := range tagSet {
		tags = append(tags, tag)
	}

	s.logger.Info("fetched tags", "count", len(tags))
	return tags, nil
}

// GetAllCountries returns all unique countries from all events
func (s *EventService) GetAllCountries(ctx context.Context) (map[string]int, error) {
	s.logger.Info("fetching all countries")

	events, err := s.FetchAllEvents(ctx)
	if err != nil {
		return nil, err
	}

	countryCount := make(map[string]int)
	for _, event := range events {
		countryCount[event.Location.CountryCode]++
	}

	s.logger.Info("fetched countries", "count", len(countryCount))
	return countryCount, nil
}

// ClearCache clears all cached data
func (s *EventService) ClearCache() {
	s.logger.Info("clearing cache")
	s.cache.Clear()
}

// applyFilters filters events based on the filter criteria
func (s *EventService) applyFilters(events []domain.Event, filter domain.Filter) []domain.Event {
	result := make([]domain.Event, 0, len(events))

	for _, event := range events {
		// Apply country filter
		if !event.MatchesCountry(filter.Country) {
			continue
		}

		// Apply tags filter
		if !event.HasAnyTag(filter.Tags) {
			continue
		}

		result = append(result, event)
	}

	return result
}

// applyPagination applies offset and limit to the results
func (s *EventService) applyPagination(events []domain.Event, offset, limit int) []domain.Event {
	if offset >= len(events) {
		return []domain.Event{}
	}

	end := offset + limit
	if end > len(events) {
		end = len(events)
	}

	return events[offset:end]
}

// generateSearchCacheKey generates a cache key for search results
func (s *EventService) generateSearchCacheKey(filter domain.Filter) string {
	return fmt.Sprintf("%s%s:%v:%d:%d",
		searchResultsPrefix,
		filter.Country,
		filter.Tags,
		filter.Offset,
		filter.Limit,
	)
}
