package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/itevents/service/internal/domain"
)

// DevEventsClient is a client for the dev.events API
type DevEventsClient struct {
	baseURL    string
	httpClient *http.Client
	maxRetries int
}

// NewDevEventsClient creates a new DevEventsClient
func NewDevEventsClient(baseURL string, timeout time.Duration, maxRetries int) *DevEventsClient {
	return &DevEventsClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: timeout,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
			},
		},
		maxRetries: maxRetries,
	}
}

// devEventsResponse represents the response from dev.events API
type devEventsResponse struct {
	Events []devEvent `json:"events"`
}

// devEvent represents an event from dev.events API
type devEvent struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Link        string   `json:"link"`
	StartDate   string   `json:"startDate"`
	EndDate     string   `json:"endDate"`
	Country     string   `json:"country"`
	CountryCode string   `json:"countryCode"`
	City        string   `json:"city"`
	Venue       string   `json:"venue"`
	Tags        []string `json:"tags"`
}

// FetchAll fetches all events from dev.events API
func (c *DevEventsClient) FetchAll(ctx context.Context) ([]domain.Event, error) {
	var lastErr error

	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		events, err := c.fetchWithRetry(ctx)
		if err == nil {
			return events, nil
		}

		lastErr = err

		if attempt < c.maxRetries {
			// Exponential backoff
			backoff := time.Duration(attempt+1) * time.Second
			select {
			case <-time.After(backoff):
				continue
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
	}

	return nil, fmt.Errorf("failed after %d retries: %w", c.maxRetries, lastErr)
}

// FetchByID fetches a specific event by ID
func (c *DevEventsClient) FetchByID(ctx context.Context, id string) (*domain.Event, error) {
	events, err := c.FetchAll(ctx)
	if err != nil {
		return nil, err
	}

	for _, event := range events {
		if event.ID == id {
			return &event, nil
		}
	}

	return nil, domain.ErrNotFound
}

// Search searches for events (filters are applied by the service layer)
func (c *DevEventsClient) Search(ctx context.Context, filter domain.Filter) ([]domain.Event, error) {
	// For simplicity, fetch all events and let the service layer filter
	return c.FetchAll(ctx)
}

// fetchWithRetry performs a single fetch attempt
func (c *DevEventsClient) fetchWithRetry(ctx context.Context) ([]domain.Event, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "IT-Events-Service/1.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, domain.NewAPIError(0, "request failed", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, domain.NewAPIError(resp.StatusCode, string(body), nil)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Try to parse as array first (common format)
	var eventsArray []devEvent
	if err := json.Unmarshal(body, &eventsArray); err == nil {
		return c.convertEvents(eventsArray), nil
	}

	// Try to parse as object with events field
	var eventsResponse devEventsResponse
	if err := json.Unmarshal(body, &eventsResponse); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return c.convertEvents(eventsResponse.Events), nil
}

// convertEvents converts dev.events API format to domain events
func (c *DevEventsClient) convertEvents(apiEvents []devEvent) []domain.Event {
	events := make([]domain.Event, 0, len(apiEvents))

	for _, apiEvent := range apiEvents {
		event := c.convertEvent(apiEvent)
		if event != nil {
			events = append(events, *event)
		}
	}

	return events
}

// convertEvent converts a single dev.events API event to domain event
func (c *DevEventsClient) convertEvent(apiEvent devEvent) *domain.Event {
	startDate, _ := time.Parse(time.RFC3339, apiEvent.StartDate)
	endDate, _ := time.Parse(time.RFC3339, apiEvent.EndDate)

	// If parsing fails, try alternative formats
	if startDate.IsZero() {
		startDate, _ = time.Parse("2006-01-02", apiEvent.StartDate)
	}
	if endDate.IsZero() {
		endDate, _ = time.Parse("2006-01-02", apiEvent.EndDate)
	}

	// Skip events with invalid dates
	if startDate.IsZero() || endDate.IsZero() {
		return nil
	}

	return &domain.Event{
		ID:    apiEvent.ID,
		Title: apiEvent.Title,
		Location: domain.Location{
			Country:     apiEvent.Country,
			CountryCode: apiEvent.CountryCode,
			City:        apiEvent.City,
			Venue:       apiEvent.Venue,
		},
		Date: domain.DateRange{
			Start: startDate,
			End:   endDate,
		},
		Description: apiEvent.Description,
		Tags:        apiEvent.Tags,
		Link:        apiEvent.Link,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
}
