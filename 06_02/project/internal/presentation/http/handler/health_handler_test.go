package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewHealthHandler(t *testing.T) {
	handler := NewHealthHandler()

	if handler == nil {
		t.Error("NewHealthHandler() returned nil")
	}
}

func TestHealthHandler_Check(t *testing.T) {
	handler := NewHealthHandler()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	handler.Check(rec, req)

	// Check status code
	if rec.Code != http.StatusOK {
		t.Errorf("status code = %d, want %d", rec.Code, http.StatusOK)
	}

	// Check content type
	contentType := rec.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Content-Type = %s, want application/json", contentType)
	}

	// Parse response
	var resp healthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Errorf("Failed to unmarshal response: %v", err)
		return
	}

	// Check response fields
	if resp.Status != "healthy" {
		t.Errorf("status = %s, want healthy", resp.Status)
	}

	if resp.Timestamp.IsZero() {
		t.Error("timestamp should not be zero")
	}

	if time.Since(resp.Timestamp) > 1*time.Second {
		t.Error("timestamp should be recent")
	}

	if resp.Services == nil {
		t.Error("services should not be nil")
	}

	if resp.Services["api"] != "up" {
		t.Errorf("services.api = %s, want up", resp.Services["api"])
	}

	if resp.Services["cache"] != "up" {
		t.Errorf("services.cache = %s, want up", resp.Services["cache"])
	}
}

func TestHealthHandler_Ready(t *testing.T) {
	handler := NewHealthHandler()

	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rec := httptest.NewRecorder()

	handler.Ready(rec, req)

	// Check status code
	if rec.Code != http.StatusOK {
		t.Errorf("status code = %d, want %d", rec.Code, http.StatusOK)
	}

	// Check content type
	contentType := rec.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Content-Type = %s, want application/json", contentType)
	}

	// Parse response
	var resp map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Errorf("Failed to unmarshal response: %v", err)
		return
	}

	// Check response
	if resp["status"] != "ready" {
		t.Errorf("status = %s, want ready", resp["status"])
	}
}

func TestHealthHandler_Live(t *testing.T) {
	handler := NewHealthHandler()

	req := httptest.NewRequest(http.MethodGet, "/live", nil)
	rec := httptest.NewRecorder()

	handler.Live(rec, req)

	// Check status code
	if rec.Code != http.StatusOK {
		t.Errorf("status code = %d, want %d", rec.Code, http.StatusOK)
	}

	// Check content type
	contentType := rec.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Content-Type = %s, want application/json", contentType)
	}

	// Parse response
	var resp map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Errorf("Failed to unmarshal response: %v", err)
		return
	}

	// Check response
	if resp["status"] != "alive" {
		t.Errorf("status = %s, want alive", resp["status"])
	}
}

func TestHealthHandler_Check_MultipleRequests(t *testing.T) {
	handler := NewHealthHandler()

	// Make multiple requests to ensure handler is stateless
	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		rec := httptest.NewRecorder()

		handler.Check(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("request %d: status code = %d, want %d", i, rec.Code, http.StatusOK)
		}
	}
}

func BenchmarkHealthHandler_Check(b *testing.B) {
	handler := NewHealthHandler()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		handler.Check(rec, req)
	}
}

func BenchmarkHealthHandler_Ready(b *testing.B) {
	handler := NewHealthHandler()
	req := httptest.NewRequest(http.MethodGet, "/ready", nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		handler.Ready(rec, req)
	}
}

func BenchmarkHealthHandler_Live(b *testing.B) {
	handler := NewHealthHandler()
	req := httptest.NewRequest(http.MethodGet, "/live", nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		handler.Live(rec, req)
	}
}
