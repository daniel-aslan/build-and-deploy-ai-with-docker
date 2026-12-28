package domain

import (
	"testing"
	"time"
)

func TestDateRange_Validate(t *testing.T) {
	now := time.Now()
	future := now.Add(24 * time.Hour)
	past := now.Add(-24 * time.Hour)

	tests := []struct {
		name    string
		dr      DateRange
		wantErr bool
	}{
		{
			name: "valid date range",
			dr: DateRange{
				Start: now,
				End:   future,
			},
			wantErr: false,
		},
		{
			name: "same start and end",
			dr: DateRange{
				Start: now,
				End:   now,
			},
			wantErr: false,
		},
		{
			name: "zero start date",
			dr: DateRange{
				Start: time.Time{},
				End:   future,
			},
			wantErr: true,
		},
		{
			name: "zero end date",
			dr: DateRange{
				Start: now,
				End:   time.Time{},
			},
			wantErr: true,
		},
		{
			name: "end before start",
			dr: DateRange{
				Start: future,
				End:   past,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.dr.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("DateRange.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestDateRange_Duration(t *testing.T) {
	tests := []struct {
		name string
		dr   DateRange
		want time.Duration
	}{
		{
			name: "one day duration",
			dr: DateRange{
				Start: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				End:   time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
			},
			want: 24 * time.Hour,
		},
		{
			name: "one hour duration",
			dr: DateRange{
				Start: time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC),
				End:   time.Date(2024, 1, 1, 11, 0, 0, 0, time.UTC),
			},
			want: 1 * time.Hour,
		},
		{
			name: "zero duration",
			dr: DateRange{
				Start: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				End:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.dr.Duration(); got != tt.want {
				t.Errorf("DateRange.Duration() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDateRange_IsUpcoming(t *testing.T) {
	now := time.Now()
	future := now.Add(24 * time.Hour)
	past := now.Add(-24 * time.Hour)

	tests := []struct {
		name string
		dr   DateRange
		want bool
	}{
		{
			name: "upcoming event",
			dr: DateRange{
				Start: future,
				End:   future.Add(24 * time.Hour),
			},
			want: true,
		},
		{
			name: "past event",
			dr: DateRange{
				Start: past,
				End:   past.Add(1 * time.Hour),
			},
			want: false,
		},
		{
			name: "ongoing event",
			dr: DateRange{
				Start: past,
				End:   future,
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.dr.IsUpcoming(); got != tt.want {
				t.Errorf("DateRange.IsUpcoming() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDateRange_IsOngoing(t *testing.T) {
	now := time.Now()
	future := now.Add(24 * time.Hour)
	past := now.Add(-24 * time.Hour)

	tests := []struct {
		name string
		dr   DateRange
		want bool
	}{
		{
			name: "ongoing event",
			dr: DateRange{
				Start: past,
				End:   future,
			},
			want: true,
		},
		{
			name: "upcoming event",
			dr: DateRange{
				Start: future,
				End:   future.Add(24 * time.Hour),
			},
			want: false,
		},
		{
			name: "past event",
			dr: DateRange{
				Start: past.Add(-24 * time.Hour),
				End:   past,
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.dr.IsOngoing(); got != tt.want {
				t.Errorf("DateRange.IsOngoing() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDateRange_IsPast(t *testing.T) {
	now := time.Now()
	future := now.Add(24 * time.Hour)
	past := now.Add(-24 * time.Hour)

	tests := []struct {
		name string
		dr   DateRange
		want bool
	}{
		{
			name: "past event",
			dr: DateRange{
				Start: past.Add(-24 * time.Hour),
				End:   past,
			},
			want: true,
		},
		{
			name: "upcoming event",
			dr: DateRange{
				Start: future,
				End:   future.Add(24 * time.Hour),
			},
			want: false,
		},
		{
			name: "ongoing event",
			dr: DateRange{
				Start: past,
				End:   future,
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.dr.IsPast(); got != tt.want {
				t.Errorf("DateRange.IsPast() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDateRange_String(t *testing.T) {
	tests := []struct {
		name string
		dr   DateRange
		want string
	}{
		{
			name: "single day event",
			dr: DateRange{
				Start: time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
				End:   time.Date(2024, 1, 15, 18, 0, 0, 0, time.UTC),
			},
			want: "Jan 15, 2024",
		},
		{
			name: "multi-day event",
			dr: DateRange{
				Start: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
				End:   time.Date(2024, 1, 18, 0, 0, 0, 0, time.UTC),
			},
			want: "Jan 15, 2024 - Jan 18, 2024",
		},
		{
			name: "event spanning months",
			dr: DateRange{
				Start: time.Date(2024, 1, 30, 0, 0, 0, 0, time.UTC),
				End:   time.Date(2024, 2, 2, 0, 0, 0, 0, time.UTC),
			},
			want: "Jan 30, 2024 - Feb 2, 2024",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.dr.String(); got != tt.want {
				t.Errorf("DateRange.String() = %v, want %v", got, tt.want)
			}
		})
	}
}
