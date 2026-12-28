package domain

import (
	"fmt"
	"time"
)

// Event represents a conference or IT event
type Event struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Location    Location  `json:"location"`
	Date        DateRange `json:"date"`
	Description string    `json:"description"`
	Tags        []string  `json:"tags"`
	Link        string    `json:"link"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Validate checks if the event is valid
func (e *Event) Validate() error {
	if e.ID == "" {
		return NewValidationError("id", "event ID is required")
	}
	if e.Title == "" {
		return NewValidationError("title", "event title is required")
	}
	if e.Link == "" {
		return NewValidationError("link", "event link is required")
	}
	if err := e.Location.Validate(); err != nil {
		return fmt.Errorf("location validation failed: %w", err)
	}
	if err := e.Date.Validate(); err != nil {
		return fmt.Errorf("date validation failed: %w", err)
	}
	return nil
}

// HasTag checks if the event has a specific tag
func (e *Event) HasTag(tag string) bool {
	for _, t := range e.Tags {
		if t == tag {
			return true
		}
	}
	return false
}

// HasAnyTag checks if the event has any of the specified tags
func (e *Event) HasAnyTag(tags []string) bool {
	if len(tags) == 0 {
		return true
	}
	for _, tag := range tags {
		if e.HasTag(tag) {
			return true
		}
	}
	return false
}

// MatchesCountry checks if the event is in the specified country
func (e *Event) MatchesCountry(countryCode string) bool {
	if countryCode == "" {
		return true
	}
	return e.Location.CountryCode == countryCode
}
