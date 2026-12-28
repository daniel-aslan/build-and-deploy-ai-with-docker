package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/itevents/service/internal/domain"
	"github.com/itevents/service/internal/presentation/http/response"
	"github.com/itevents/service/internal/usecase"
)

// Mock implementations for testing
type mockEventRepository struct {
	fetchAllFunc  func(ctx context.Context) ([]domain.Event, error)
	fetchByIDFunc func(ctx context.Context, id string) (*domain.Event, error)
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
	return m.FetchAll(ctx)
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

func createTestEvent() domain.Event {
	return domain.Event{
		ID:    "1",
		Title: "Test Event",
		Location: domain.Location{
			Country:     "United States",
			CountryCode: "US",
			City:        "San Francisco",
		},
		Date: domain.DateRange{
			Start: time.Date(2024, 9, 15, 0, 0, 0, 0, time.UTC),
			End:   time.Date(2024, 9, 17, 0, 0, 0, 0, time.UTC),
		},
		Tags: []string{"golang", "conference"},
		Link: "https://example.com",
	}
}

func TestNewEventHandler(t *testing.T) {
	repo := &mockEventRepository{}
	cache := newMockCache()
	logger := &mockLogger{}
	service := usecase.NewEventService(repo, cache, logger)

	handler := NewEventHandler(service)

	if handler == nil {
		t.Error("NewEventHandler() returned nil")
	}
}

func TestEventHandler_GetAllEvents(t *testing.T) {
	tests := []struct {
		name           string
		queryParams    string
		setupRepo      func() *mockEventRepository
		wantStatusCode int
		checkResponse  func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name:        "successful request with default params",
			queryParams: "",
			setupRepo: func() *mockEventRepository {
				return &mockEventRepository{
					fetchAllFunc: func(ctx context.Context) ([]domain.Event, error) {
						return []domain.Event{createTestEvent()}, nil
					},
				}
			},
			wantStatusCode: http.StatusOK,
			checkResponse: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var resp response.Response
				if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
					t.Errorf("Failed to unmarshal response: %v", err)
				}
				if resp.Meta == nil {
					t.Error("Response should have meta")
				}
			},
		},
		{
			name:        "with country filter",
			queryParams: "?country=US",
			setupRepo: func() *mockEventRepository {
				return &mockEventRepository{
					fetchAllFunc: func(ctx context.Context) ([]domain.Event, error) {
						return []domain.Event{createTestEvent()}, nil
					},
				}
			},
			wantStatusCode: http.StatusOK,
		},
		{
			name:        "invalid limit",
			queryParams: "?limit=1000",
			setupRepo: func() *mockEventRepository {
				return &mockEventRepository{
					fetchAllFunc: func(ctx context.Context) ([]domain.Event, error) {
						return []domain.Event{}, nil
					},
				}
			},
			wantStatusCode: http.StatusUnprocessableEntity,
		},
		{
			name:        "service error",
			queryParams: "",
			setupRepo: func() *mockEventRepository {
				return &mockEventRepository{
					fetchAllFunc: func(ctx context.Context) ([]domain.Event, error) {
						return nil, errors.New("internal error")
					},
				}
			},
			wantStatusCode: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := usecase.NewEventService(tt.setupRepo(), newMockCache(), &mockLogger{})
			handler := NewEventHandler(service)

			req := httptest.NewRequest(http.MethodGet, "/api/v1/events"+tt.queryParams, nil)
			rec := httptest.NewRecorder()

			handler.GetAllEvents(rec, req)

			if rec.Code != tt.wantStatusCode {
				t.Errorf("status code = %d, want %d", rec.Code, tt.wantStatusCode)
			}

			if tt.checkResponse != nil {
				tt.checkResponse(t, rec)
			}
		})
	}
}

func TestEventHandler_GetEventByID(t *testing.T) {
	testEvent := createTestEvent()

	tests := []struct {
		name           string
		eventID        string
		setupRepo      func() *mockEventRepository
		wantStatusCode int
	}{
		{
			name:    "successful request",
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
			wantStatusCode: http.StatusOK,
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
			wantStatusCode: http.StatusNotFound,
		},
		{
			name:    "service error",
			eventID: "1",
			setupRepo: func() *mockEventRepository {
				return &mockEventRepository{
					fetchByIDFunc: func(ctx context.Context, id string) (*domain.Event, error) {
						return nil, errors.New("database error")
					},
				}
			},
			wantStatusCode: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := usecase.NewEventService(tt.setupRepo(), newMockCache(), &mockLogger{})
			handler := NewEventHandler(service)

			req := httptest.NewRequest(http.MethodGet, "/api/v1/events/"+tt.eventID, nil)
			rec := httptest.NewRecorder()

			// Setup chi context
			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("id", tt.eventID)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

			handler.GetEventByID(rec, req)

			if rec.Code != tt.wantStatusCode {
				t.Errorf("status code = %d, want %d", rec.Code, tt.wantStatusCode)
			}
		})
	}
}

func TestEventHandler_GetEventByID_EmptyID(t *testing.T) {
	repo := &mockEventRepository{
		fetchByIDFunc: func(ctx context.Context, id string) (*domain.Event, error) {
			t.Error("Service should not be called with empty ID")
			return nil, nil
		},
	}

	service := usecase.NewEventService(repo, newMockCache(), &mockLogger{})
	handler := NewEventHandler(service)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/events/", nil)
	rec := httptest.NewRecorder()

	// Setup chi context with empty ID
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	handler.GetEventByID(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status code = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestEventHandler_GetAllTags(t *testing.T) {
	tests := []struct {
		name           string
		setupRepo      func() *mockEventRepository
		wantStatusCode int
	}{
		{
			name: "successful request",
			setupRepo: func() *mockEventRepository {
				return &mockEventRepository{
					fetchAllFunc: func(ctx context.Context) ([]domain.Event, error) {
						events := []domain.Event{createTestEvent()}
						return events, nil
					},
				}
			},
			wantStatusCode: http.StatusOK,
		},
		{
			name: "service error",
			setupRepo: func() *mockEventRepository {
				return &mockEventRepository{
					fetchAllFunc: func(ctx context.Context) ([]domain.Event, error) {
						return nil, errors.New("database error")
					},
				}
			},
			wantStatusCode: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := usecase.NewEventService(tt.setupRepo(), newMockCache(), &mockLogger{})
			handler := NewEventHandler(service)

			req := httptest.NewRequest(http.MethodGet, "/api/v1/tags", nil)
			rec := httptest.NewRecorder()

			handler.GetAllTags(rec, req)

			if rec.Code != tt.wantStatusCode {
				t.Errorf("status code = %d, want %d", rec.Code, tt.wantStatusCode)
			}
		})
	}
}

func TestEventHandler_GetAllCountries(t *testing.T) {
	tests := []struct {
		name           string
		setupRepo      func() *mockEventRepository
		wantStatusCode int
	}{
		{
			name: "successful request",
			setupRepo: func() *mockEventRepository {
				return &mockEventRepository{
					fetchAllFunc: func(ctx context.Context) ([]domain.Event, error) {
						return []domain.Event{createTestEvent()}, nil
					},
				}
			},
			wantStatusCode: http.StatusOK,
		},
		{
			name: "service error",
			setupRepo: func() *mockEventRepository {
				return &mockEventRepository{
					fetchAllFunc: func(ctx context.Context) ([]domain.Event, error) {
						return nil, errors.New("database error")
					},
				}
			},
			wantStatusCode: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := usecase.NewEventService(tt.setupRepo(), newMockCache(), &mockLogger{})
			handler := NewEventHandler(service)

			req := httptest.NewRequest(http.MethodGet, "/api/v1/countries", nil)
			rec := httptest.NewRecorder()

			handler.GetAllCountries(rec, req)

			if rec.Code != tt.wantStatusCode {
				t.Errorf("status code = %d, want %d", rec.Code, tt.wantStatusCode)
			}
		})
	}
}
