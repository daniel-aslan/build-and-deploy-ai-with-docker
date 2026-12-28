package request

import (
	"net/http"
	"net/url"
	"testing"
)

func TestParseFilterFromRequest(t *testing.T) {
	tests := []struct {
		name       string
		queryParam string
		checkFunc  func(*testing.T, interface{})
	}{
		{
			name:       "default values - no params",
			queryParam: "",
			checkFunc: func(t *testing.T, f interface{}) {
				type FilterType struct {
					Country string
					Tags    []string
					Limit   int
					Offset  int
				}
				filter := f.(FilterType)
				if filter.Country != "" {
					t.Errorf("Country = %s, want empty", filter.Country)
				}
				if filter.Limit != 50 {
					t.Errorf("Limit = %d, want 50", filter.Limit)
				}
				if filter.Offset != 0 {
					t.Errorf("Offset = %d, want 0", filter.Offset)
				}
			},
		},
		{
			name:       "country filter",
			queryParam: "country=US",
			checkFunc: func(t *testing.T, f interface{}) {
				type FilterType struct{ Country string }
				filter := f.(FilterType)
				if filter.Country != "US" {
					t.Errorf("Country = %s, want 'US'", filter.Country)
				}
			},
		},
		{
			name:       "country filter with spaces",
			queryParam: "country=  US  ",
			checkFunc: func(t *testing.T, f interface{}) {
				type FilterType struct{ Country string }
				filter := f.(FilterType)
				if filter.Country != "US" {
					t.Errorf("Country = %s, want 'US' (trimmed)", filter.Country)
				}
			},
		},
		{
			name:       "single tag",
			queryParam: "tags=golang",
			checkFunc: func(t *testing.T, f interface{}) {
				type FilterType struct{ Tags []string }
				filter := f.(FilterType)
				if len(filter.Tags) != 1 {
					t.Errorf("len(Tags) = %d, want 1", len(filter.Tags))
				}
				if len(filter.Tags) > 0 && filter.Tags[0] != "golang" {
					t.Errorf("Tags[0] = %s, want 'golang'", filter.Tags[0])
				}
			},
		},
		{
			name:       "multiple tags",
			queryParam: "tags=golang,kubernetes,docker",
			checkFunc: func(t *testing.T, f interface{}) {
				type FilterType struct{ Tags []string }
				filter := f.(FilterType)
				if len(filter.Tags) != 3 {
					t.Errorf("len(Tags) = %d, want 3", len(filter.Tags))
				}
			},
		},
		{
			name:       "tags with spaces",
			queryParam: "tags= golang , kubernetes , docker ",
			checkFunc: func(t *testing.T, f interface{}) {
				type FilterType struct{ Tags []string }
				filter := f.(FilterType)
				if len(filter.Tags) != 3 {
					t.Errorf("len(Tags) = %d, want 3", len(filter.Tags))
				}
				for _, tag := range filter.Tags {
					if tag == " golang " || tag == " kubernetes " {
						t.Errorf("Tags should be trimmed, got: %q", tag)
					}
				}
			},
		},
		{
			name:       "empty tags parameter",
			queryParam: "tags=",
			checkFunc: func(t *testing.T, f interface{}) {
				type FilterType struct{ Tags []string }
				filter := f.(FilterType)
				if len(filter.Tags) != 0 {
					t.Errorf("len(Tags) = %d, want 0", len(filter.Tags))
				}
			},
		},
		{
			name:       "custom limit",
			queryParam: "limit=25",
			checkFunc: func(t *testing.T, f interface{}) {
				type FilterType struct{ Limit int }
				filter := f.(FilterType)
				if filter.Limit != 25 {
					t.Errorf("Limit = %d, want 25", filter.Limit)
				}
			},
		},
		{
			name:       "custom offset",
			queryParam: "offset=10",
			checkFunc: func(t *testing.T, f interface{}) {
				type FilterType struct{ Offset int }
				filter := f.(FilterType)
				if filter.Offset != 10 {
					t.Errorf("Offset = %d, want 10", filter.Offset)
				}
			},
		},
		{
			name:       "invalid limit - use default",
			queryParam: "limit=invalid",
			checkFunc: func(t *testing.T, f interface{}) {
				type FilterType struct{ Limit int }
				filter := f.(FilterType)
				if filter.Limit != 50 {
					t.Errorf("Limit = %d, want 50 (default on invalid)", filter.Limit)
				}
			},
		},
		{
			name:       "negative limit - use default",
			queryParam: "limit=-10",
			checkFunc: func(t *testing.T, f interface{}) {
				type FilterType struct{ Limit int }
				filter := f.(FilterType)
				if filter.Limit != 50 {
					t.Errorf("Limit = %d, want 50 (default on negative)", filter.Limit)
				}
			},
		},
		{
			name:       "invalid offset - use default",
			queryParam: "offset=invalid",
			checkFunc: func(t *testing.T, f interface{}) {
				type FilterType struct{ Offset int }
				filter := f.(FilterType)
				if filter.Offset != 0 {
					t.Errorf("Offset = %d, want 0 (default on invalid)", filter.Offset)
				}
			},
		},
		{
			name:       "combined filters",
			queryParam: "country=US&tags=golang,kubernetes&limit=20&offset=5",
			checkFunc: func(t *testing.T, f interface{}) {
				type FilterType struct {
					Country string
					Tags    []string
					Limit   int
					Offset  int
				}
				filter := f.(FilterType)
				if filter.Country != "US" {
					t.Errorf("Country = %s, want 'US'", filter.Country)
				}
				if len(filter.Tags) != 2 {
					t.Errorf("len(Tags) = %d, want 2", len(filter.Tags))
				}
				if filter.Limit != 20 {
					t.Errorf("Limit = %d, want 20", filter.Limit)
				}
				if filter.Offset != 5 {
					t.Errorf("Offset = %d, want 5", filter.Offset)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := &http.Request{
				URL: &url.URL{
					RawQuery: tt.queryParam,
				},
			}

			filter := ParseFilterFromRequest(req)
			tt.checkFunc(t, filter)
		})
	}
}

func TestValidateFilter(t *testing.T) {
	type FilterType struct {
		Country string
		Tags    []string
		Limit   int
		Offset  int
	}

	tests := []struct {
		name        string
		filter      FilterType
		wantErrors  int
		checkErrors func(*testing.T, map[string]string)
	}{
		{
			name: "valid filter",
			filter: FilterType{
				Country: "US",
				Tags:    []string{"golang"},
				Limit:   50,
				Offset:  0,
			},
			wantErrors: 0,
		},
		{
			name: "limit too small",
			filter: FilterType{
				Limit:  0,
				Offset: 0,
			},
			wantErrors: 1,
			checkErrors: func(t *testing.T, errors map[string]string) {
				if _, ok := errors["limit"]; !ok {
					t.Error("Should have 'limit' error")
				}
			},
		},
		{
			name: "limit too large",
			filter: FilterType{
				Limit:  101,
				Offset: 0,
			},
			wantErrors: 1,
			checkErrors: func(t *testing.T, errors map[string]string) {
				if _, ok := errors["limit"]; !ok {
					t.Error("Should have 'limit' error")
				}
			},
		},
		{
			name: "negative offset",
			filter: FilterType{
				Limit:  50,
				Offset: -1,
			},
			wantErrors: 1,
			checkErrors: func(t *testing.T, errors map[string]string) {
				if _, ok := errors["offset"]; !ok {
					t.Error("Should have 'offset' error")
				}
			},
		},
		{
			name: "invalid country code - too short",
			filter: FilterType{
				Country: "U",
				Limit:   50,
				Offset:  0,
			},
			wantErrors: 1,
			checkErrors: func(t *testing.T, errors map[string]string) {
				if _, ok := errors["country"]; !ok {
					t.Error("Should have 'country' error")
				}
			},
		},
		{
			name: "invalid country code - too long",
			filter: FilterType{
				Country: "USA",
				Limit:   50,
				Offset:  0,
			},
			wantErrors: 1,
			checkErrors: func(t *testing.T, errors map[string]string) {
				if _, ok := errors["country"]; !ok {
					t.Error("Should have 'country' error")
				}
			},
		},
		{
			name: "multiple errors",
			filter: FilterType{
				Country: "USA",
				Limit:   200,
				Offset:  -5,
			},
			wantErrors: 3,
		},
		{
			name: "valid country code",
			filter: FilterType{
				Country: "US",
				Limit:   50,
				Offset:  0,
			},
			wantErrors: 0,
		},
		{
			name: "empty country code is valid",
			filter: FilterType{
				Country: "",
				Limit:   50,
				Offset:  0,
			},
			wantErrors: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errors := ValidateFilter(tt.filter)

			if len(errors) != tt.wantErrors {
				t.Errorf("ValidateFilter() returned %d errors, want %d", len(errors), tt.wantErrors)
				for k, v := range errors {
					t.Logf("  %s: %s", k, v)
				}
			}

			if tt.checkErrors != nil && len(errors) > 0 {
				tt.checkErrors(t, errors)
			}
		})
	}
}

func BenchmarkParseFilterFromRequest(b *testing.B) {
	req := &http.Request{
		URL: &url.URL{
			RawQuery: "country=US&tags=golang,kubernetes&limit=25&offset=10",
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ParseFilterFromRequest(req)
	}
}

func BenchmarkValidateFilter(b *testing.B) {
	type FilterType struct {
		Country string
		Tags    []string
		Limit   int
		Offset  int
	}

	filter := FilterType{
		Country: "US",
		Tags:    []string{"golang", "kubernetes"},
		Limit:   50,
		Offset:  0,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ValidateFilter(filter)
	}
}
