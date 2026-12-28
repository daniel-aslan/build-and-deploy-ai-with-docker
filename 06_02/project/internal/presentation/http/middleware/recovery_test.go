package middleware

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestRecovery(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	tests := []struct {
		name           string
		handler        http.HandlerFunc
		wantStatusCode int
		shouldPanic    bool
	}{
		{
			name: "normal execution - no panic",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte("success"))
			},
			wantStatusCode: http.StatusOK,
			shouldPanic:    false,
		},
		{
			name: "panic with string",
			handler: func(w http.ResponseWriter, r *http.Request) {
				panic("something went wrong")
			},
			wantStatusCode: http.StatusInternalServerError,
			shouldPanic:    true,
		},
		{
			name: "panic with error",
			handler: func(w http.ResponseWriter, r *http.Request) {
				panic(http.ErrAbortHandler)
			},
			wantStatusCode: http.StatusInternalServerError,
			shouldPanic:    true,
		},
		{
			name: "panic with struct",
			handler: func(w http.ResponseWriter, r *http.Request) {
				panic(struct{ Message string }{"custom error"})
			},
			wantStatusCode: http.StatusInternalServerError,
			shouldPanic:    true,
		},
		{
			name: "panic with nil",
			handler: func(w http.ResponseWriter, r *http.Request) {
				panic(nil)
			},
			wantStatusCode: http.StatusInternalServerError,
			shouldPanic:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := Recovery(logger)(tt.handler)

			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			rec := httptest.NewRecorder()

			// Should not panic - recovery middleware should catch it
			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatusCode {
				t.Errorf("status code = %d, want %d", rec.Code, tt.wantStatusCode)
			}

			if tt.shouldPanic {
				// Verify JSON error response
				contentType := rec.Header().Get("Content-Type")
				if contentType != "application/json" {
					t.Errorf("Content-Type = %s, want application/json", contentType)
				}

				// Parse error response
				var errorResp map[string]interface{}
				if err := json.Unmarshal(rec.Body.Bytes(), &errorResp); err != nil {
					t.Errorf("Failed to unmarshal error response: %v", err)
				}

				// Check error structure
				if errorResp["error"] == nil {
					t.Error("Response should contain 'error' field")
				}
			}
		})
	}
}

func TestRecovery_PreservesResponse(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Custom-Header", "test-value")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	})

	handler := Recovery(logger)(testHandler)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	// Check response is preserved
	if rec.Code != http.StatusOK {
		t.Errorf("status code = %d, want %d", rec.Code, http.StatusOK)
	}

	if rec.Body.String() != "success" {
		t.Errorf("response body = %s, want 'success'", rec.Body.String())
	}

	if rec.Header().Get("X-Custom-Header") != "test-value" {
		t.Error("Custom header should be preserved")
	}
}

func TestRecovery_PanicAfterWrite(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("partial response"))
		panic("panic after write")
	})

	handler := Recovery(logger)(testHandler)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	// The first status code wins (already written)
	if rec.Code != http.StatusOK {
		t.Errorf("status code = %d, want %d (first write wins)", rec.Code, http.StatusOK)
	}
}

func TestRecovery_LogsRequestDetails(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("test panic")
	})

	handler := Recovery(logger)(testHandler)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/events", nil)
	req.Header.Set("User-Agent", "test-agent")
	rec := httptest.NewRecorder()

	// Should log method and path without panicking
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status code = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

func TestRecovery_MultipleRequests(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// Test that recovery middleware can handle multiple panics
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("test panic")
	})

	handler := Recovery(logger)(testHandler)

	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Errorf("request %d: status code = %d, want %d", i, rec.Code, http.StatusInternalServerError)
		}
	}
}

func TestRecovery_ErrorResponseFormat(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("test panic")
	})

	handler := Recovery(logger)(testHandler)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	// Parse and validate error response structure
	var response map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal error response: %v", err)
	}

	errorObj, ok := response["error"].(map[string]interface{})
	if !ok {
		t.Fatal("Response should contain 'error' object")
	}

	if errorObj["code"] != "INTERNAL_SERVER_ERROR" {
		t.Errorf("error.code = %v, want 'INTERNAL_SERVER_ERROR'", errorObj["code"])
	}

	if errorObj["message"] == nil || errorObj["message"] == "" {
		t.Error("error.message should not be empty")
	}
}

func BenchmarkRecovery(b *testing.B) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("test"))
	})

	handler := Recovery(logger)(testHandler)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
	}
}

func BenchmarkRecoveryWithPanic(b *testing.B) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("benchmark panic")
	})

	handler := Recovery(logger)(testHandler)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
	}
}

func BenchmarkRecoveryParallel(b *testing.B) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handler := Recovery(logger)(testHandler)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		for pb.Next() {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
		}
	})
}
