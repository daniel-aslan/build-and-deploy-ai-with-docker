package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/itevents/service/internal/domain"
)

// Mock implementations
type mockEventRepository struct {
	fetchAllFunc  func(ctx context.Context) ([]domain.Event, error)
	fetchByIDFunc func(ctx context.Context, id string) (*domain.Event, error)
	searchFunc    func(ctx context.Context, filter domain.Filter) ([]domain.Event, error)
}

func (m *mockEventRepository) FetchAll(ctx context.Context) ([]domain.Event, error) {
	if m.fetchAllFunc != nil {
		return m.fetchAllFunc(ctx)
	}
	return []domain.Event{}, nil
}

func (m *mockEventRepository) FetchByID(ctx context.Context, id string) (*domain.Event, error) {
	if m.fetchByIDFunc != nil {
		return m.fetchByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *mockEventRepository) Search(ctx context.Context, filter domain.Filter) ([]domain.Event, error) {
	if m.searchFunc != nil {
		return m.searchFunc(ctx, filter)
	}
	return []domain.Event{}, nil
}

type mockCache struct {
	data map[string]interface{}
}

func newMockCache() *mockCache {
	return &mockCache{
		data: make(map[string]interface{}),
	}
}

func (m *mockCache) Get(key string) (interface{}, bool) {
	val, ok := m.data[key]
	return val, ok
}

func (m *mockCache) Set(key string, value interface{}, ttl time.Duration) {
	m.data[key] = value
}

func (m *mockCache) Delete(key string) {
	delete(m.data, key)
}

func (m *mockCache) Clear() {
	m.data = make(map[string]interface{})
}

type mockLogger struct{}

func (m *mockLogger) Debug(msg string, args ...interface{}) {}
func (m *mockLogger) Info(msg string, args ...interface{})  {}
func (m *mockLogger) Warn(msg string, args ...interface{})  {}
func (m *mockLogger) Error(msg string, args ...interface{}) {}

func createTestEvents() []domain.Event {
	return []domain.Event{
		{
			ID:    "1",
			Title: "GopherCon 2024",
			Location: domain.Location{
				Country:     "United States",
				CountryCode: "US",
				City:        "San Diego",
			},
			Date: domain.DateRange{
				Start: time.Date(2024, 9, 15, 0, 0, 0, 0, time.UTC),
				End:   time.Date(2024, 9, 17, 0, 0, 0, 0, time.UTC),
			},
			Tags: []string{"golang", "conference"},
			Link: "https://gophercon.com",
		},
		{
			ID:    "2",
			Title: "KubeCon Europe",
			Location: domain.Location{
				Country:     "France",
				CountryCode: "FR",
				City:        "Paris",
			},
			Date: domain.DateRange{
				Start: time.Date(2024, 3, 19, 0, 0, 0, 0, time.UTC),
				End:   time.Date(2024, 3, 22, 0, 0, 0, 0, time.UTC),
			},
			Tags: []string{"kubernetes", "cloud", "conference"},
			Link: "https://kubecon.io",
		},
		{
			ID:    "3",
			Title: "DockerCon",
			Location: domain.Location{
				Country:     "United States",
				CountryCode: "US",
				City:        "Los Angeles",
			},
			Date: domain.DateRange{
				Start: time.Date(2024, 5, 7, 0, 0, 0, 0, time.UTC),
				End:   time.Date(2024, 5, 9, 0, 0, 0, 0, time.UTC),
			},
			Tags: []string{"docker", "containers"},
			Link: "https://dockercon.com",
		},
	}
}

func TestNewEventService(t *testing.T) {
	repo := &mockEventRepository{}
	cache := newMockCache()
	logger := &mockLogger{}

	service := NewEventService(repo, cache, logger)

	if service == nil {
		t.Error("NewEventService() returned nil")
	}
	if service.repo == nil {
		t.Error("NewEventService() repo is nil")
	}
	if service.cache == nil {
		t.Error("NewEventService() cache is nil")
	}
	if service.logger == nil {
		t.Error("NewEventService() logger is nil")
	}
}

func TestEventService_FetchAllEvents(t *testing.T) {
	tests := []struct {
		name      string
		setupRepo func() *mockEventRepository
		setupCache func() *mockCache
		wantCount int
		wantErr   bool
	}{
		{
			name: "successful fetch from repository",
			setupRepo: func() *mockEventRepository {
				return &mockEventRepository{
					fetchAllFunc: func(ctx context.Context) ([]domain.Event, error) {
						return createTestEvents(), nil
					},
				}
			},
			setupCache: newMockCache,
			wantCount:  3,
			wantErr:    false,
		},
		{
			name: "fetch from cache",
			setupRepo: func() *mockEventRepository {
				return &mockEventRepository{
					fetchAllFunc: func(ctx context.Context) ([]domain.Event, error) {
						t.Error("Repository should not be called when cache is available")
						return nil, errors.New("should not be called")
					},
				}
			},
			setupCache: func() *mockCache {
				cache := newMockCache()
				cache.Set("all_events", createTestEvents(), time.Hour)
				return cache
			},
			wantCount: 3,
			wantErr:   false,
		},
		{
			name: "repository error",
			setupRepo: func() *mockEventRepository {
				return &mockEventRepository{
					fetchAllFunc: func(ctx context.Context) ([]domain.Event, error) {
						return nil, errors.New("database error")
					},
				}
			},
			setupCache: newMockCache,
			wantCount:  0,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewEventService(tt.setupRepo(), tt.setupCache(), &mockLogger{})
			events, err := service.FetchAllEvents(context.Background())

			if (err != nil) != tt.wantErr {
				t.Errorf("FetchAllEvents() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && len(events) != tt.wantCount {
				t.Errorf("FetchAllEvents() returned %d events, want %d", len(events), tt.wantCount)
			}
		})
	}
}

func TestEventService_FetchEventByID(t *testing.T) {
	testEvent := createTestEvents()[0]

	tests := []struct {
		name       string
		eventID    string
		setupRepo  func() *mockEventRepository
		setupCache func() *mockCache
		wantEvent  bool
		wantErr    bool
		errType    error
	}{
		{
			name:    "successful fetch from repository",
			eventID: "1",
			setupRepo: func() *mockEventRepository {
				return &mockEventRepository{
					fetchByIDFunc: func(ctx context.Context, id string) (*domain.Event, error) {
						if id == "1" {
							event := testEvent
							return &event, nil
						}
						return nil, nil
					},
				}
			},
			setupCache: newMockCache,
			wantEvent:  true,
			wantErr:    false,
		},
		{
			name:    "fetch from cache",
			eventID: "1",
			setupRepo: func() *mockEventRepository {
				return &mockEventRepository{
					fetchByIDFunc: func(ctx context.Context, id string) (*domain.Event, error) {
						t.Error("Repository should not be called when cache is available")
						return nil, errors.New("should not be called")
					},
				}
			},
			setupCache: func() *mockCache {
				cache := newMockCache()
				event := testEvent
				cache.Set("event_by_id:1", &event, time.Hour)
				return cache
			},
			wantEvent: true,
			wantErr:   false,
		},
		{
			name:    "event not found",
			eventID: "999",
			setupRepo: func() *mockEventRepository {
				return &mockEventRepository{
					fetchByIDFunc: func(ctx context.Context, id string) (*domain.Event, error) {
						return nil, nil
					},
				}
			},
			setupCache: newMockCache,
			wantEvent:  false,
			wantErr:    true,
			errType:    domain.ErrNotFound,
		},
		{
			name:    "repository error",
			eventID: "1",
			setupRepo: func() *mockEventRepository {
				return &mockEventRepository{
					fetchByIDFunc: func(ctx context.Context, id string) (*domain.Event, error) {
						return nil, errors.New("database error")
					},
				}
			},
			setupCache: newMockCache,
			wantEvent:  false,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewEventService(tt.setupRepo(), tt.setupCache(), &mockLogger{})
			event, err := service.FetchEventByID(context.Background(), tt.eventID)

			if (err != nil) != tt.wantErr {
				t.Errorf("FetchEventByID() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.errType != nil && !errors.Is(err, tt.errType) {
				t.Errorf("FetchEventByID() error = %v, want error type %v", err, tt.errType)
			}

			if tt.wantEvent && event == nil {
				t.Error("FetchEventByID() returned nil event, want non-nil")
			}

			if !tt.wantEvent && event != nil {
				t.Error("FetchEventByID() returned event, want nil")
			}
		})
	}
}

func TestEventService_SearchEvents(t *testing.T) {
	tests := []struct {
		name      string
		filter    domain.Filter
		setupRepo func() *mockEventRepository
		wantCount int
		wantErr   bool
	}{
		{
			name: "search with country filter",
			filter: domain.Filter{
				Country: "US",
				Limit:   50,
				Offset:  0,
			},
			setupRepo: func() *mockEventRepository {
				return &mockEventRepository{
					fetchAllFunc: func(ctx context.Context) ([]domain.Event, error) {
						return createTestEvents(), nil
					},
				}
			},
			wantCount: 2,
			wantErr:   false,
		},
		{
			name: "search with tags filter",
			filter: domain.Filter{
				Tags:   []string{"kubernetes"},
				Limit:  50,
				Offset: 0,
			},
			setupRepo: func() *mockEventRepository {
				return &mockEventRepository{
					fetchAllFunc: func(ctx context.Context) ([]domain.Event, error) {
						return createTestEvents(), nil
					},
				}
			},
			wantCount: 1,
			wantErr:   false,
		},
		{
			name: "search with pagination",
			filter: domain.Filter{
				Limit:  1,
				Offset: 0,
			},
			setupRepo: func() *mockEventRepository {
				return &mockEventRepository{
					fetchAllFunc: func(ctx context.Context) ([]domain.Event, error) {
						return createTestEvents(), nil
					},
				}
			},
			wantCount: 1,
			wantErr:   false,
		},
		{
			name: "invalid filter",
			filter: domain.Filter{
				Limit:  -1,
				Offset: 0,
			},
			setupRepo: func() *mockEventRepository {
				return &mockEventRepository{}
			},
			wantCount: 0,
			wantErr:   true,
		},
		{
			name: "offset beyond results",
			filter: domain.Filter{
				Limit:  50,
				Offset: 100,
			},
			setupRepo: func() *mockEventRepository {
				return &mockEventRepository{
					fetchAllFunc: func(ctx context.Context) ([]domain.Event, error) {
						return createTestEvents(), nil
					},
				}
			},
			wantCount: 0,
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cache := newMockCache()
			service := NewEventService(tt.setupRepo(), cache, &mockLogger{})
			events, err := service.SearchEvents(context.Background(), tt.filter)

			if (err != nil) != tt.wantErr {
				t.Errorf("SearchEvents() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && len(events) != tt.wantCount {
				t.Errorf("SearchEvents() returned %d events, want %d", len(events), tt.wantCount)
			}
		})
	}
}

func TestEventService_GetAllTags(t *testing.T) {
	tests := []struct {
		name       string
		setupRepo  func() *mockEventRepository
		wantMinLen int
		wantErr    bool
	}{
		{
			name: "successful fetch of tags",
			setupRepo: func() *mockEventRepository {
				return &mockEventRepository{
					fetchAllFunc: func(ctx context.Context) ([]domain.Event, error) {
						return createTestEvents(), nil
					},
				}
			},
			wantMinLen: 4, // At least golang, conference, kubernetes, cloud, docker, containers
			wantErr:    false,
		},
		{
			name: "repository error",
			setupRepo: func() *mockEventRepository {
				return &mockEventRepository{
					fetchAllFunc: func(ctx context.Context) ([]domain.Event, error) {
						return nil, errors.New("database error")
					},
				}
			},
			wantMinLen: 0,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewEventService(tt.setupRepo(), newMockCache(), &mockLogger{})
			tags, err := service.GetAllTags(context.Background())

			if (err != nil) != tt.wantErr {
				t.Errorf("GetAllTags() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && len(tags) < tt.wantMinLen {
				t.Errorf("GetAllTags() returned %d tags, want at least %d", len(tags), tt.wantMinLen)
			}
		})
	}
}

func TestEventService_GetAllCountries(t *testing.T) {
	tests := []struct {
		name      string
		setupRepo func() *mockEventRepository
		wantUS    int
		wantFR    int
		wantErr   bool
	}{
		{
			name: "successful fetch of countries",
			setupRepo: func() *mockEventRepository {
				return &mockEventRepository{
					fetchAllFunc: func(ctx context.Context) ([]domain.Event, error) {
						return createTestEvents(), nil
					},
				}
			},
			wantUS:  2,
			wantFR:  1,
			wantErr: false,
		},
		{
			name: "repository error",
			setupRepo: func() *mockEventRepository {
				return &mockEventRepository{
					fetchAllFunc: func(ctx context.Context) ([]domain.Event, error) {
						return nil, errors.New("database error")
					},
				}
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewEventService(tt.setupRepo(), newMockCache(), &mockLogger{})
			countries, err := service.GetAllCountries(context.Background())

			if (err != nil) != tt.wantErr {
				t.Errorf("GetAllCountries() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if count, ok := countries["US"]; !ok || count != tt.wantUS {
					t.Errorf("GetAllCountries() US count = %d, want %d", count, tt.wantUS)
				}
				if count, ok := countries["FR"]; !ok || count != tt.wantFR {
					t.Errorf("GetAllCountries() FR count = %d, want %d", count, tt.wantFR)
				}
			}
		})
	}
}

func TestEventService_ClearCache(t *testing.T) {
	cache := newMockCache()
	service := NewEventService(&mockEventRepository{}, cache, &mockLogger{})

	// Add something to cache
	cache.Set("test_key", "test_value", time.Hour)

	if _, found := cache.Get("test_key"); !found {
		t.Error("Cache should contain test_key before clearing")
	}

	service.ClearCache()

	if _, found := cache.Get("test_key"); found {
		t.Error("Cache should be empty after clearing")
	}
}

func TestEventService_applyFilters(t *testing.T) {
	service := NewEventService(&mockEventRepository{}, newMockCache(), &mockLogger{})
	events := createTestEvents()

	tests := []struct {
		name      string
		filter    domain.Filter
		wantCount int
	}{
		{
			name: "no filters",
			filter: domain.Filter{
				Limit:  50,
				Offset: 0,
			},
			wantCount: 3,
		},
		{
			name: "country filter US",
			filter: domain.Filter{
				Country: "US",
				Limit:   50,
				Offset:  0,
			},
			wantCount: 2,
		},
		{
			name: "country filter FR",
			filter: domain.Filter{
				Country: "FR",
				Limit:   50,
				Offset:  0,
			},
			wantCount: 1,
		},
		{
			name: "tags filter",
			filter: domain.Filter{
				Tags:   []string{"kubernetes"},
				Limit:  50,
				Offset: 0,
			},
			wantCount: 1,
		},
		{
			name: "combined filters",
			filter: domain.Filter{
				Country: "US",
				Tags:    []string{"golang"},
				Limit:   50,
				Offset:  0,
			},
			wantCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filtered := service.applyFilters(events, tt.filter)
			if len(filtered) != tt.wantCount {
				t.Errorf("applyFilters() returned %d events, want %d", len(filtered), tt.wantCount)
			}
		})
	}
}

func TestEventService_applyPagination(t *testing.T) {
	service := NewEventService(&mockEventRepository{}, newMockCache(), &mockLogger{})
	events := createTestEvents()

	tests := []struct {
		name      string
		offset    int
		limit     int
		wantCount int
	}{
		{
			name:      "first page",
			offset:    0,
			limit:     2,
			wantCount: 2,
		},
		{
			name:      "second page",
			offset:    2,
			limit:     2,
			wantCount: 1,
		},
		{
			name:      "offset beyond results",
			offset:    10,
			limit:     5,
			wantCount: 0,
		},
		{
			name:      "limit exceeds available",
			offset:    1,
			limit:     10,
			wantCount: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paginated := service.applyPagination(events, tt.offset, tt.limit)
			if len(paginated) != tt.wantCount {
				t.Errorf("applyPagination() returned %d events, want %d", len(paginated), tt.wantCount)
			}
		})
	}
}
