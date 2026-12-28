package domain

import "testing"

func TestNewFilter(t *testing.T) {
	filter := NewFilter()

	if filter.Limit != 50 {
		t.Errorf("NewFilter() Limit = %d, want 50", filter.Limit)
	}
	if filter.Offset != 0 {
		t.Errorf("NewFilter() Offset = %d, want 0", filter.Offset)
	}
	if filter.Country != "" {
		t.Errorf("NewFilter() Country = %s, want empty string", filter.Country)
	}
	if len(filter.Tags) != 0 {
		t.Errorf("NewFilter() Tags length = %d, want 0", len(filter.Tags))
	}
}

func TestFilter_Validate(t *testing.T) {
	tests := []struct {
		name    string
		filter  Filter
		wantErr bool
	}{
		{
			name: "valid filter with defaults",
			filter: Filter{
				Limit:  50,
				Offset: 0,
			},
			wantErr: false,
		},
		{
			name: "valid filter with country",
			filter: Filter{
				Country: "US",
				Limit:   20,
				Offset:  0,
			},
			wantErr: false,
		},
		{
			name: "valid filter with tags",
			filter: Filter{
				Tags:   []string{"golang", "kubernetes"},
				Limit:  100,
				Offset: 10,
			},
			wantErr: false,
		},
		{
			name: "negative limit",
			filter: Filter{
				Limit:  -1,
				Offset: 0,
			},
			wantErr: true,
		},
		{
			name: "limit exceeds maximum",
			filter: Filter{
				Limit:  101,
				Offset: 0,
			},
			wantErr: true,
		},
		{
			name: "negative offset",
			filter: Filter{
				Limit:  50,
				Offset: -1,
			},
			wantErr: true,
		},
		{
			name: "zero limit",
			filter: Filter{
				Limit:  0,
				Offset: 0,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.filter.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Filter.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestFilter_HasCountryFilter(t *testing.T) {
	tests := []struct {
		name   string
		filter Filter
		want   bool
	}{
		{
			name: "has country filter",
			filter: Filter{
				Country: "US",
			},
			want: true,
		},
		{
			name: "no country filter",
			filter: Filter{
				Country: "",
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.filter.HasCountryFilter(); got != tt.want {
				t.Errorf("Filter.HasCountryFilter() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFilter_HasTagsFilter(t *testing.T) {
	tests := []struct {
		name   string
		filter Filter
		want   bool
	}{
		{
			name: "has tags filter",
			filter: Filter{
				Tags: []string{"golang"},
			},
			want: true,
		},
		{
			name: "no tags filter - empty slice",
			filter: Filter{
				Tags: []string{},
			},
			want: false,
		},
		{
			name: "no tags filter - nil slice",
			filter: Filter{
				Tags: nil,
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.filter.HasTagsFilter(); got != tt.want {
				t.Errorf("Filter.HasTagsFilter() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFilter_IsEmpty(t *testing.T) {
	tests := []struct {
		name   string
		filter Filter
		want   bool
	}{
		{
			name: "empty filter",
			filter: Filter{
				Country: "",
				Tags:    nil,
			},
			want: true,
		},
		{
			name: "has country filter",
			filter: Filter{
				Country: "US",
				Tags:    nil,
			},
			want: false,
		},
		{
			name: "has tags filter",
			filter: Filter{
				Country: "",
				Tags:    []string{"golang"},
			},
			want: false,
		},
		{
			name: "has both filters",
			filter: Filter{
				Country: "US",
				Tags:    []string{"golang"},
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.filter.IsEmpty(); got != tt.want {
				t.Errorf("Filter.IsEmpty() = %v, want %v", got, tt.want)
			}
		})
	}
}
