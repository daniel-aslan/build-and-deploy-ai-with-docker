package domain

import (
	"testing"
)

func TestLocation_Validate(t *testing.T) {
	tests := []struct {
		name    string
		loc     Location
		wantErr bool
	}{
		{
			name: "valid location with all fields",
			loc: Location{
				Country:     "United States",
				CountryCode: "US",
				City:        "San Francisco",
				Venue:       "Moscone Center",
				Latitude:    37.7749,
				Longitude:   -122.4194,
			},
			wantErr: false,
		},
		{
			name: "valid location with only country code",
			loc: Location{
				CountryCode: "DE",
			},
			wantErr: false,
		},
		{
			name: "missing country code",
			loc: Location{
				Country: "United States",
				City:    "San Francisco",
			},
			wantErr: true,
		},
		{
			name: "invalid country code - too short",
			loc: Location{
				CountryCode: "U",
			},
			wantErr: true,
		},
		{
			name: "invalid country code - too long",
			loc: Location{
				CountryCode: "USA",
			},
			wantErr: true,
		},
		{
			name: "invalid country code - lowercase",
			loc: Location{
				CountryCode: "us",
			},
			wantErr: true,
		},
		{
			name: "invalid country code - mixed case",
			loc: Location{
				CountryCode: "Us",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.loc.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Location.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestLocation_String(t *testing.T) {
	tests := []struct {
		name string
		loc  Location
		want string
	}{
		{
			name: "full location with city and country",
			loc: Location{
				Country:     "United States",
				CountryCode: "US",
				City:        "San Francisco",
			},
			want: "San Francisco, United States",
		},
		{
			name: "location with city and country code only",
			loc: Location{
				CountryCode: "US",
				City:        "San Francisco",
			},
			want: "San Francisco, US",
		},
		{
			name: "location with country only",
			loc: Location{
				Country:     "United States",
				CountryCode: "US",
			},
			want: "United States",
		},
		{
			name: "location with country code only",
			loc: Location{
				CountryCode: "DE",
			},
			want: "DE",
		},
		{
			name: "empty location",
			loc:  Location{},
			want: "Unknown Location",
		},
		{
			name: "location with venue but no city",
			loc: Location{
				CountryCode: "US",
				Venue:       "Moscone Center",
			},
			want: "US",
		},
		{
			name: "location with all fields",
			loc: Location{
				Country:     "Germany",
				CountryCode: "DE",
				City:        "Berlin",
				Venue:       "Conference Hall",
			},
			want: "Berlin, Germany",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.loc.String(); got != tt.want {
				t.Errorf("Location.String() = %v, want %v", got, tt.want)
			}
		})
	}
}
