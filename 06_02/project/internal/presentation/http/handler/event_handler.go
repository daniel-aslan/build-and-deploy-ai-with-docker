package handler

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/itevents/service/internal/domain"
	"github.com/itevents/service/internal/presentation/http/request"
	"github.com/itevents/service/internal/presentation/http/response"
	"github.com/itevents/service/internal/usecase"
)

// EventHandler handles event-related HTTP requests
type EventHandler struct {
	service usecase.EventService
}

// NewEventHandler creates a new EventHandler
func NewEventHandler(service *usecase.EventService) *EventHandler {
	return &EventHandler{
		service: *service,
	}
}

// GetAllEvents handles GET /api/v1/events
func (h *EventHandler) GetAllEvents(w http.ResponseWriter, r *http.Request) {
	filter := request.ParseFilterFromRequest(r)

	// Validate filter
	if validationErrors := request.ValidateFilter(filter); len(validationErrors) > 0 {
		details := make(map[string]interface{})
		for k, v := range validationErrors {
			details[k] = v
		}
		response.ValidationError(w, "Invalid filter parameters", details)
		return
	}

	// Search events
	events, err := h.service.SearchEvents(r.Context(), filter)
	if err != nil {
		response.InternalServerError(w, "Failed to fetch events")
		return
	}

	// Prepare metadata
	meta := &response.Meta{
		Total:  len(events),
		Limit:  filter.Limit,
		Offset: filter.Offset,
		Cached: false, // TODO: Track cache hits
	}

	response.JSONWithMeta(w, http.StatusOK, events, meta)
}

// GetEventByID handles GET /api/v1/events/{id}
func (h *EventHandler) GetEventByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.BadRequest(w, "Event ID is required")
		return
	}

	event, err := h.service.FetchEventByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			response.NotFound(w, "Event not found")
			return
		}
		response.InternalServerError(w, "Failed to fetch event")
		return
	}

	response.JSON(w, http.StatusOK, event)
}

// GetAllTags handles GET /api/v1/tags
func (h *EventHandler) GetAllTags(w http.ResponseWriter, r *http.Request) {
	tags, err := h.service.GetAllTags(r.Context())
	if err != nil {
		response.InternalServerError(w, "Failed to fetch tags")
		return
	}

	response.JSON(w, http.StatusOK, tags)
}

// GetAllCountries handles GET /api/v1/countries
func (h *EventHandler) GetAllCountries(w http.ResponseWriter, r *http.Request) {
	countries, err := h.service.GetAllCountries(r.Context())
	if err != nil {
		response.InternalServerError(w, "Failed to fetch countries")
		return
	}

	// Convert to array format with country codes and counts
	type countryInfo struct {
		Code  string `json:"code"`
		Count int    `json:"count"`
	}

	result := make([]countryInfo, 0, len(countries))
	for code, count := range countries {
		result = append(result, countryInfo{
			Code:  code,
			Count: count,
		})
	}

	response.JSON(w, http.StatusOK, result)
}
