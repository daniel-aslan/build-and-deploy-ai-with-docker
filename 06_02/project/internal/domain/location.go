package domain

import (
	"fmt"
	"strings"
)

// Location represents event location details
type Location struct {
	Country     string  `json:"country"`
	CountryCode string  `json:"country_code"`
	City        string  `json:"city"`
	Venue       string  `json:"venue"`
	Latitude    float64 `json:"latitude,omitempty"`
	Longitude   float64 `json:"longitude,omitempty"`
}

// Validate checks if the location is valid
func (l *Location) Validate() error {
	if l.CountryCode == "" {
		return NewValidationError("country_code", "country code is required")
	}
	// Basic ISO 3166-1 alpha-2 validation (2 uppercase letters)
	if len(l.CountryCode) != 2 || l.CountryCode != strings.ToUpper(l.CountryCode) {
		return NewValidationError("country_code", "country code must be ISO 3166-1 alpha-2 format (e.g., US, DE)")
	}
	return nil
}

// String returns a human-readable location string
func (l *Location) String() string {
	parts := []string{}
	if l.City != "" {
		parts = append(parts, l.City)
	}
	if l.Country != "" {
		parts = append(parts, l.Country)
	} else if l.CountryCode != "" {
		parts = append(parts, l.CountryCode)
	}
	if len(parts) == 0 {
		return "Unknown Location"
	}
	return fmt.Sprintf("%s", strings.Join(parts, ", "))
}
