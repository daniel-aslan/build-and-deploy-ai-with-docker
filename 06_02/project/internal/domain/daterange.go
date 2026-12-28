package domain

import (
	"fmt"
	"time"
)

// DateRange represents event start and end dates
type DateRange struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// Validate checks if the date range is valid
func (d *DateRange) Validate() error {
	if d.Start.IsZero() {
		return NewValidationError("start", "start date is required")
	}
	if d.End.IsZero() {
		return NewValidationError("end", "end date is required")
	}
	if d.End.Before(d.Start) {
		return NewValidationError("end", "end date must be after start date")
	}
	return nil
}

// Duration returns the duration of the event
func (d *DateRange) Duration() time.Duration {
	return d.End.Sub(d.Start)
}

// IsUpcoming checks if the event hasn't started yet
func (d *DateRange) IsUpcoming() bool {
	return time.Now().Before(d.Start)
}

// IsOngoing checks if the event is currently happening
func (d *DateRange) IsOngoing() bool {
	now := time.Now()
	return now.After(d.Start) && now.Before(d.End)
}

// IsPast checks if the event has ended
func (d *DateRange) IsPast() bool {
	return time.Now().After(d.End)
}

// String returns a human-readable date range string
func (d *DateRange) String() string {
	layout := "Jan 2, 2006"
	if d.Start.Format("2006-01-02") == d.End.Format("2006-01-02") {
		return d.Start.Format(layout)
	}
	return fmt.Sprintf("%s - %s", d.Start.Format(layout), d.End.Format(layout))
}
