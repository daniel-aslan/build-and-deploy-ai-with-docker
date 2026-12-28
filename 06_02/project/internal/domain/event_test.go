package domain

import (
	"testing"
	"time"
)

func TestEvent_Validate(t *testing.T) {
	tests := []struct {
		name    string
		event   Event
		wantErr bool
	}{
		{
			name: "valid event",
			event: Event{
				ID:    "test-1",
				Title: "Test Event",
				Link:  "https://example.com",
				Location: Location{
					CountryCode: "US",
					Country:     "United States",
					City:        "San Francisco",
				},
				Date: DateRange{
					Start: time.Now(),
					End:   time.Now().Add(24 * time.Hour),
				},
			},
			wantErr: false,
		},
		{
			name: "missing ID",
			event: Event{
				Title: "Test Event",
				Link:  "https://example.com",
				Location: Location{
					CountryCode: "US",
				},
				Date: DateRange{
					Start: time.Now(),
					End:   time.Now().Add(24 * time.Hour),
				},
			},
			wantErr: true,
		},
		{
			name: "missing title",
			event: Event{
				ID:   "test-1",
				Link: "https://example.com",
				Location: Location{
					CountryCode: "US",
				},
				Date: DateRange{
					Start: time.Now(),
					End:   time.Now().Add(24 * time.Hour),
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.event.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Event.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestEvent_HasTag(t *testing.T) {
	event := Event{
		Tags: []string{"golang", "kubernetes", "docker"},
	}

	tests := []struct {
		name string
		tag  string
		want bool
	}{
		{"existing tag", "golang", true},
		{"non-existing tag", "python", false},
		{"empty tag", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := event.HasTag(tt.tag); got != tt.want {
				t.Errorf("Event.HasTag() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEvent_MatchesCountry(t *testing.T) {
	event := Event{
		Location: Location{
			CountryCode: "US",
		},
	}

	tests := []struct {
		name        string
		countryCode string
		want        bool
	}{
		{"matching country", "US", true},
		{"non-matching country", "DE", false},
		{"empty country (should match)", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := event.MatchesCountry(tt.countryCode); got != tt.want {
				t.Errorf("Event.MatchesCountry() = %v, want %v", got, tt.want)
			}
		})
	}
}
