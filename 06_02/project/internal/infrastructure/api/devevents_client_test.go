package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/itevents/service/internal/domain"
)

func TestNewDevEventsClient(t *testing.T) {
	baseURL := "https://api.example.com"
	timeout := 30 * time.Second
	maxRetries := 3

	client := NewDevEventsClient(baseURL, timeout, maxRetries)

	if client == nil {
		t.Error("NewDevEventsClient() returned nil")
	}

	if client.baseURL != baseURL {
		t.Errorf("baseURL = %s, want %s", client.baseURL, baseURL)
	}

	if client.maxRetries != maxRetries {
		t.Errorf("maxRetries = %d, want %d", client.maxRetries, maxRetries)
	}

	if client.httpClient == nil {
		t.Error("httpClient should not be nil")
	}

	if client.httpClient.Timeout != timeout {
		t.Errorf("httpClient.Timeout = %v, want %v", client.httpClient.Timeout, timeout)
	}
}

func TestDevEventsClient_FetchAll_Success(t *testing.T) {
	tests := []struct {
		name         string
		responseBody string
		wantCount    int
	}{
		{
			name: "array response format",
			responseBody: `[
				{
					"id": "1",
					"title": "Test Event",
					"description": "Test Description",
					"link": "https://example.com",
					"startDate": "2024-09-15T00:00:00Z",
					"endDate": "2024-09-17T00:00:00Z",
					"country": "United States",
					"countryCode": "US",
					"city": "San Diego",
					"venue": "Convention Center",
					"tags": ["golang", "conference"]
				}
			]`,
			wantCount: 1,
		},
		{
			name: "object response format",
			responseBody: `{
				"events": [
					{
						"id": "1",
						"title": "Test Event",
						"description": "Test Description",
						"link": "https://example.com",
						"startDate": "2024-09-15T00:00:00Z",
						"endDate": "2024-09-17T00:00:00Z",
						"country": "United States",
						"countryCode": "US",
						"city": "San Diego",
						"venue": "Convention Center",
						"tags": ["golang", "conference"]
					}
				]
			}`,
			wantCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(tt.responseBody))
			}))
			defer server.Close()

			client := NewDevEventsClient(server.URL, 10*time.Second, 2)
			events, err := client.FetchAll(context.Background())

			if err != nil {
				t.Errorf("FetchAll() error = %v, want nil", err)
				return
			}

			if len(events) != tt.wantCount {
				t.Errorf("FetchAll() returned %d events, want %d", len(events), tt.wantCount)
			}
		})
	}
}

func TestDevEventsClient_FetchAll_AlternativeDateFormat(t *testing.T) {
	responseBody := `[
		{
			"id": "1",
			"title": "Test Event",
			"description": "Test Description",
			"link": "https://example.com",
			"startDate": "2024-09-15",
			"endDate": "2024-09-17",
			"country": "United States",
			"countryCode": "US",
			"city": "San Diego",
			"venue": "Convention Center",
			"tags": ["golang"]
		}
	]`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(responseBody))
	}))
	defer server.Close()

	client := NewDevEventsClient(server.URL, 10*time.Second, 2)
	events, err := client.FetchAll(context.Background())

	if err != nil {
		t.Errorf("FetchAll() error = %v, want nil", err)
		return
	}

	if len(events) != 1 {
		t.Errorf("FetchAll() returned %d events, want 1", len(events))
	}
}

func TestDevEventsClient_FetchAll_InvalidDates(t *testing.T) {
	responseBody := `[
		{
			"id": "1",
			"title": "Test Event",
			"description": "Test Description",
			"link": "https://example.com",
			"startDate": "invalid",
			"endDate": "invalid",
			"country": "United States",
			"countryCode": "US",
			"city": "San Diego",
			"tags": ["golang"]
		}
	]`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(responseBody))
	}))
	defer server.Close()

	client := NewDevEventsClient(server.URL, 10*time.Second, 2)
	events, err := client.FetchAll(context.Background())

	if err != nil {
		t.Errorf("FetchAll() error = %v, want nil", err)
		return
	}

	// Events with invalid dates should be skipped
	if len(events) != 0 {
		t.Errorf("FetchAll() returned %d events, want 0 (invalid dates should be skipped)", len(events))
	}
}

func TestDevEventsClient_FetchAll_HTTPError(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		wantErr    bool
	}{
		{
			name:       "404 not found",
			statusCode: http.StatusNotFound,
			wantErr:    true,
		},
		{
			name:       "500 internal server error",
			statusCode: http.StatusInternalServerError,
			wantErr:    true,
		},
		{
			name:       "503 service unavailable",
			statusCode: http.StatusServiceUnavailable,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.statusCode)
				w.Write([]byte("error"))
			}))
			defer server.Close()

			client := NewDevEventsClient(server.URL, 10*time.Second, 0)
			_, err := client.FetchAll(context.Background())

			if (err != nil) != tt.wantErr {
				t.Errorf("FetchAll() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestDevEventsClient_FetchAll_InvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("invalid json"))
	}))
	defer server.Close()

	client := NewDevEventsClient(server.URL, 10*time.Second, 0)
	_, err := client.FetchAll(context.Background())

	if err == nil {
		t.Error("FetchAll() should return error for invalid JSON")
	}
}

func TestDevEventsClient_FetchAll_Retry(t *testing.T) {
	attemptCount := 0

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attemptCount++
		if attemptCount < 2 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		// Success on second attempt
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode([]devEvent{
			{
				ID:          "1",
				Title:       "Test Event",
				Link:        "https://example.com",
				StartDate:   "2024-09-15T00:00:00Z",
				EndDate:     "2024-09-17T00:00:00Z",
				CountryCode: "US",
			},
		})
	}))
	defer server.Close()

	client := NewDevEventsClient(server.URL, 10*time.Second, 2)
	events, err := client.FetchAll(context.Background())

	if err != nil {
		t.Errorf("FetchAll() error = %v, want nil (should succeed after retry)", err)
	}

	if attemptCount < 2 {
		t.Errorf("Expected at least 2 attempts, got %d", attemptCount)
	}

	if len(events) != 1 {
		t.Errorf("FetchAll() returned %d events, want 1", len(events))
	}
}

func TestDevEventsClient_FetchAll_ContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	client := NewDevEventsClient(server.URL, 10*time.Second, 3)
	_, err := client.FetchAll(ctx)

	if err == nil {
		t.Error("FetchAll() should return error when context is cancelled")
	}
}

func TestDevEventsClient_FetchByID_Success(t *testing.T) {
	responseBody := `[
		{
			"id": "1",
			"title": "Event 1",
			"description": "Description 1",
			"link": "https://example.com/1",
			"startDate": "2024-09-15T00:00:00Z",
			"endDate": "2024-09-17T00:00:00Z",
			"countryCode": "US",
			"tags": ["golang"]
		},
		{
			"id": "2",
			"title": "Event 2",
			"description": "Description 2",
			"link": "https://example.com/2",
			"startDate": "2024-10-01T00:00:00Z",
			"endDate": "2024-10-03T00:00:00Z",
			"countryCode": "FR",
			"tags": ["kubernetes"]
		}
	]`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(responseBody))
	}))
	defer server.Close()

	client := NewDevEventsClient(server.URL, 10*time.Second, 2)

	// Test fetching existing event
	event, err := client.FetchByID(context.Background(), "1")

	if err != nil {
		t.Errorf("FetchByID() error = %v, want nil", err)
	}

	if event == nil {
		t.Error("FetchByID() returned nil event")
		return
	}

	if event.ID != "1" {
		t.Errorf("FetchByID() event.ID = %s, want '1'", event.ID)
	}

	if event.Title != "Event 1" {
		t.Errorf("FetchByID() event.Title = %s, want 'Event 1'", event.Title)
	}
}

func TestDevEventsClient_FetchByID_NotFound(t *testing.T) {
	responseBody := `[
		{
			"id": "1",
			"title": "Event 1",
			"link": "https://example.com/1",
			"startDate": "2024-09-15T00:00:00Z",
			"endDate": "2024-09-17T00:00:00Z",
			"countryCode": "US",
			"tags": ["golang"]
		}
	]`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(responseBody))
	}))
	defer server.Close()

	client := NewDevEventsClient(server.URL, 10*time.Second, 2)
	event, err := client.FetchByID(context.Background(), "999")

	if err != domain.ErrNotFound {
		t.Errorf("FetchByID() error = %v, want %v", err, domain.ErrNotFound)
	}

	if event != nil {
		t.Error("FetchByID() should return nil event when not found")
	}
}

func TestDevEventsClient_Search(t *testing.T) {
	responseBody := `[
		{
			"id": "1",
			"title": "Test Event",
			"link": "https://example.com",
			"startDate": "2024-09-15T00:00:00Z",
			"endDate": "2024-09-17T00:00:00Z",
			"countryCode": "US",
			"tags": ["golang"]
		}
	]`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(responseBody))
	}))
	defer server.Close()

	client := NewDevEventsClient(server.URL, 10*time.Second, 2)
	filter := domain.Filter{
		Country: "US",
		Limit:   50,
		Offset:  0,
	}

	events, err := client.Search(context.Background(), filter)

	if err != nil {
		t.Errorf("Search() error = %v, want nil", err)
	}

	if len(events) != 1 {
		t.Errorf("Search() returned %d events, want 1", len(events))
	}
}

func TestDevEventsClient_convertEvent(t *testing.T) {
	client := NewDevEventsClient("http://example.com", 10*time.Second, 2)

	tests := []struct {
		name      string
		apiEvent  devEvent
		wantNil   bool
		checkFunc func(*testing.T, *domain.Event)
	}{
		{
			name: "valid event with RFC3339 dates",
			apiEvent: devEvent{
				ID:          "1",
				Title:       "Test Event",
				Description: "Test Description",
				Link:        "https://example.com",
				StartDate:   "2024-09-15T10:00:00Z",
				EndDate:     "2024-09-17T18:00:00Z",
				Country:     "United States",
				CountryCode: "US",
				City:        "San Diego",
				Venue:       "Convention Center",
				Tags:        []string{"golang", "conference"},
			},
			wantNil: false,
			checkFunc: func(t *testing.T, event *domain.Event) {
				if event.ID != "1" {
					t.Errorf("event.ID = %s, want '1'", event.ID)
				}
				if event.Title != "Test Event" {
					t.Errorf("event.Title = %s, want 'Test Event'", event.Title)
				}
				if event.Location.CountryCode != "US" {
					t.Errorf("event.Location.CountryCode = %s, want 'US'", event.Location.CountryCode)
				}
				if len(event.Tags) != 2 {
					t.Errorf("len(event.Tags) = %d, want 2", len(event.Tags))
				}
			},
		},
		{
			name: "valid event with date format",
			apiEvent: devEvent{
				ID:          "2",
				Title:       "Test Event 2",
				Link:        "https://example.com",
				StartDate:   "2024-09-15",
				EndDate:     "2024-09-17",
				CountryCode: "DE",
			},
			wantNil: false,
			checkFunc: func(t *testing.T, event *domain.Event) {
				if event.ID != "2" {
					t.Errorf("event.ID = %s, want '2'", event.ID)
				}
			},
		},
		{
			name: "invalid start date",
			apiEvent: devEvent{
				ID:          "3",
				Title:       "Invalid Event",
				Link:        "https://example.com",
				StartDate:   "invalid",
				EndDate:     "2024-09-17T00:00:00Z",
				CountryCode: "US",
			},
			wantNil: true,
		},
		{
			name: "invalid end date",
			apiEvent: devEvent{
				ID:          "4",
				Title:       "Invalid Event",
				Link:        "https://example.com",
				StartDate:   "2024-09-15T00:00:00Z",
				EndDate:     "invalid",
				CountryCode: "US",
			},
			wantNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := client.convertEvent(tt.apiEvent)

			if tt.wantNil && event != nil {
				t.Error("convertEvent() should return nil for invalid event")
			}

			if !tt.wantNil && event == nil {
				t.Error("convertEvent() should not return nil for valid event")
			}

			if !tt.wantNil && event != nil && tt.checkFunc != nil {
				tt.checkFunc(t, event)
			}
		})
	}
}
