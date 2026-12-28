package response

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestJSON(t *testing.T) {
	tests := []struct {
		name           string
		statusCode     int
		data           interface{}
		checkResponse  func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name:       "string data",
			statusCode: http.StatusOK,
			data:       "Hello, World!",
			checkResponse: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var resp Response
				if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
					t.Errorf("Failed to unmarshal response: %v", err)
				}
				if resp.Data.(string) != "Hello, World!" {
					t.Errorf("Data = %v, want 'Hello, World!'", resp.Data)
				}
			},
		},
		{
			name:       "slice data",
			statusCode: http.StatusOK,
			data:       []string{"item1", "item2", "item3"},
			checkResponse: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var resp Response
				if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
					t.Errorf("Failed to unmarshal response: %v", err)
				}
			},
		},
		{
			name:       "map data",
			statusCode: http.StatusOK,
			data:       map[string]string{"key": "value"},
			checkResponse: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var resp Response
				if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
					t.Errorf("Failed to unmarshal response: %v", err)
				}
			},
		},
		{
			name:       "nil data",
			statusCode: http.StatusOK,
			data:       nil,
			checkResponse: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var resp Response
				if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
					t.Errorf("Failed to unmarshal response: %v", err)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			JSON(rec, tt.statusCode, tt.data)

			if rec.Code != tt.statusCode {
				t.Errorf("status code = %d, want %d", rec.Code, tt.statusCode)
			}

			contentType := rec.Header().Get("Content-Type")
			if contentType != "application/json" {
				t.Errorf("Content-Type = %s, want application/json", contentType)
			}

			if tt.checkResponse != nil {
				tt.checkResponse(t, rec)
			}
		})
	}
}

func TestJSONWithMeta(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		data       interface{}
		meta       *Meta
		checkFunc  func(*testing.T, *Response)
	}{
		{
			name:       "with meta",
			statusCode: http.StatusOK,
			data:       []string{"item1", "item2"},
			meta: &Meta{
				Total:  2,
				Limit:  50,
				Offset: 0,
				Cached: false,
			},
			checkFunc: func(t *testing.T, resp *Response) {
				if resp.Meta == nil {
					t.Error("Meta should not be nil")
					return
				}
				if resp.Meta.Total != 2 {
					t.Errorf("Meta.Total = %d, want 2", resp.Meta.Total)
				}
				if resp.Meta.Limit != 50 {
					t.Errorf("Meta.Limit = %d, want 50", resp.Meta.Limit)
				}
			},
		},
		{
			name:       "with cached flag",
			statusCode: http.StatusOK,
			data:       []string{},
			meta: &Meta{
				Total:  0,
				Limit:  10,
				Offset: 5,
				Cached: true,
			},
			checkFunc: func(t *testing.T, resp *Response) {
				if resp.Meta == nil {
					t.Error("Meta should not be nil")
					return
				}
				if !resp.Meta.Cached {
					t.Error("Meta.Cached should be true")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			JSONWithMeta(rec, tt.statusCode, tt.data, tt.meta)

			if rec.Code != tt.statusCode {
				t.Errorf("status code = %d, want %d", rec.Code, tt.statusCode)
			}

			contentType := rec.Header().Get("Content-Type")
			if contentType != "application/json" {
				t.Errorf("Content-Type = %s, want application/json", contentType)
			}

			var resp Response
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
				t.Fatalf("Failed to unmarshal response: %v", err)
			}

			if tt.checkFunc != nil {
				tt.checkFunc(t, &resp)
			}
		})
	}
}

func TestError(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		code       string
		message    string
		details    map[string]interface{}
		checkFunc  func(*testing.T, *Response)
	}{
		{
			name:       "simple error",
			statusCode: http.StatusBadRequest,
			code:       "BAD_REQUEST",
			message:    "Invalid input",
			details:    nil,
			checkFunc: func(t *testing.T, resp *Response) {
				if resp.Error == nil {
					t.Error("Error should not be nil")
					return
				}
				if resp.Error.Code != "BAD_REQUEST" {
					t.Errorf("Error.Code = %s, want 'BAD_REQUEST'", resp.Error.Code)
				}
				if resp.Error.Message != "Invalid input" {
					t.Errorf("Error.Message = %s, want 'Invalid input'", resp.Error.Message)
				}
			},
		},
		{
			name:       "error with details",
			statusCode: http.StatusUnprocessableEntity,
			code:       "VALIDATION_ERROR",
			message:    "Validation failed",
			details: map[string]interface{}{
				"field": "email",
				"error": "invalid format",
			},
			checkFunc: func(t *testing.T, resp *Response) {
				if resp.Error == nil {
					t.Error("Error should not be nil")
					return
				}
				if resp.Error.Details == nil {
					t.Error("Error.Details should not be nil")
					return
				}
				if resp.Error.Details["field"] != "email" {
					t.Errorf("Error.Details.field = %v, want 'email'", resp.Error.Details["field"])
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			Error(rec, tt.statusCode, tt.code, tt.message, tt.details)

			if rec.Code != tt.statusCode {
				t.Errorf("status code = %d, want %d", rec.Code, tt.statusCode)
			}

			contentType := rec.Header().Get("Content-Type")
			if contentType != "application/json" {
				t.Errorf("Content-Type = %s, want application/json", contentType)
			}

			var resp Response
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
				t.Fatalf("Failed to unmarshal response: %v", err)
			}

			if tt.checkFunc != nil {
				tt.checkFunc(t, &resp)
			}
		})
	}
}

func TestBadRequest(t *testing.T) {
	rec := httptest.NewRecorder()
	BadRequest(rec, "Invalid request")

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status code = %d, want %d", rec.Code, http.StatusBadRequest)
	}

	var resp Response
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if resp.Error == nil {
		t.Error("Error should not be nil")
		return
	}

	if resp.Error.Code != "BAD_REQUEST" {
		t.Errorf("Error.Code = %s, want 'BAD_REQUEST'", resp.Error.Code)
	}

	if resp.Error.Message != "Invalid request" {
		t.Errorf("Error.Message = %s, want 'Invalid request'", resp.Error.Message)
	}
}

func TestNotFound(t *testing.T) {
	rec := httptest.NewRecorder()
	NotFound(rec, "Resource not found")

	if rec.Code != http.StatusNotFound {
		t.Errorf("status code = %d, want %d", rec.Code, http.StatusNotFound)
	}

	var resp Response
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if resp.Error == nil {
		t.Error("Error should not be nil")
		return
	}

	if resp.Error.Code != "NOT_FOUND" {
		t.Errorf("Error.Code = %s, want 'NOT_FOUND'", resp.Error.Code)
	}
}

func TestInternalServerError(t *testing.T) {
	rec := httptest.NewRecorder()
	InternalServerError(rec, "Something went wrong")

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status code = %d, want %d", rec.Code, http.StatusInternalServerError)
	}

	var resp Response
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if resp.Error == nil {
		t.Error("Error should not be nil")
		return
	}

	if resp.Error.Code != "INTERNAL_SERVER_ERROR" {
		t.Errorf("Error.Code = %s, want 'INTERNAL_SERVER_ERROR'", resp.Error.Code)
	}
}

func TestValidationError(t *testing.T) {
	details := map[string]interface{}{
		"email": "invalid format",
		"age":   "must be positive",
	}

	rec := httptest.NewRecorder()
	ValidationError(rec, "Validation failed", details)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("status code = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}

	var resp Response
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if resp.Error == nil {
		t.Error("Error should not be nil")
		return
	}

	if resp.Error.Code != "VALIDATION_ERROR" {
		t.Errorf("Error.Code = %s, want 'VALIDATION_ERROR'", resp.Error.Code)
	}

	if resp.Error.Details == nil {
		t.Error("Error.Details should not be nil")
		return
	}

	if len(resp.Error.Details) != 2 {
		t.Errorf("len(Error.Details) = %d, want 2", len(resp.Error.Details))
	}
}

func TestResponse_Struct(t *testing.T) {
	// Test that Response struct can be properly marshaled and unmarshaled
	original := Response{
		Data: map[string]string{"key": "value"},
		Meta: &Meta{
			Total:  10,
			Limit:  5,
			Offset: 0,
			Cached: true,
		},
		Error: nil,
	}

	jsonBytes, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Failed to marshal response: %v", err)
	}

	var decoded Response
	if err := json.Unmarshal(jsonBytes, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if decoded.Meta == nil {
		t.Error("Decoded Meta should not be nil")
	}
}

func BenchmarkJSON(b *testing.B) {
	data := map[string]string{"key": "value"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		JSON(rec, http.StatusOK, data)
	}
}

func BenchmarkJSONWithMeta(b *testing.B) {
	data := []string{"item1", "item2", "item3"}
	meta := &Meta{Total: 3, Limit: 50, Offset: 0, Cached: false}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		JSONWithMeta(rec, http.StatusOK, data, meta)
	}
}

func BenchmarkError(b *testing.B) {
	details := map[string]interface{}{"field": "email", "error": "invalid"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		Error(rec, http.StatusBadRequest, "BAD_REQUEST", "Invalid input", details)
	}
}
