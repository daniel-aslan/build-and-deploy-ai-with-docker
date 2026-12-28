package domain

// Filter represents search/filter criteria
type Filter struct {
	Country string   `json:"country,omitempty"`
	Tags    []string `json:"tags,omitempty"`
	Limit   int      `json:"limit"`
	Offset  int      `json:"offset"`
}

// NewFilter creates a new filter with default values
func NewFilter() *Filter {
	return &Filter{
		Limit:  50,
		Offset: 0,
	}
}

// Validate checks if the filter is valid
func (f *Filter) Validate() error {
	if f.Limit < 0 || f.Limit > 100 {
		return NewValidationError("limit", "limit must be between 0 and 100")
	}
	if f.Offset < 0 {
		return NewValidationError("offset", "offset must be non-negative")
	}
	return nil
}

// HasCountryFilter checks if country filter is applied
func (f *Filter) HasCountryFilter() bool {
	return f.Country != ""
}

// HasTagsFilter checks if tags filter is applied
func (f *Filter) HasTagsFilter() bool {
	return len(f.Tags) > 0
}

// IsEmpty checks if no filters are applied
func (f *Filter) IsEmpty() bool {
	return !f.HasCountryFilter() && !f.HasTagsFilter()
}
