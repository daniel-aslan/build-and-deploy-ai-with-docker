package request

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/itevents/service/internal/domain"
)

// ParseFilterFromRequest extracts filter parameters from HTTP request
func ParseFilterFromRequest(r *http.Request) domain.Filter {
	query := r.URL.Query()

	filter := domain.Filter{
		Country: strings.TrimSpace(query.Get("country")),
		Limit:   50,
		Offset:  0,
	}

	// Parse tags
	if tagsParam := query.Get("tags"); tagsParam != "" {
		tags := strings.Split(tagsParam, ",")
		filter.Tags = make([]string, 0, len(tags))
		for _, tag := range tags {
			trimmed := strings.TrimSpace(tag)
			if trimmed != "" {
				filter.Tags = append(filter.Tags, trimmed)
			}
		}
	}

	// Parse limit
	if limitParam := query.Get("limit"); limitParam != "" {
		if limit, err := strconv.Atoi(limitParam); err == nil && limit > 0 {
			filter.Limit = limit
		}
	}

	// Parse offset
	if offsetParam := query.Get("offset"); offsetParam != "" {
		if offset, err := strconv.Atoi(offsetParam); err == nil && offset >= 0 {
			filter.Offset = offset
		}
	}

	return filter
}

// ValidateFilter validates filter parameters
func ValidateFilter(filter domain.Filter) map[string]string {
	errors := make(map[string]string)

	if filter.Limit < 1 || filter.Limit > 100 {
		errors["limit"] = "limit must be between 1 and 100"
	}

	if filter.Offset < 0 {
		errors["offset"] = "offset must be non-negative"
	}

	if filter.Country != "" && len(filter.Country) != 2 {
		errors["country"] = "country must be a 2-letter ISO code"
	}

	return errors
}
