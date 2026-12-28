package middleware

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/go-chi/chi/v5/middleware"
)

func TestLogging(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	tests := []struct {
		name           string
		method         string
		path           string
		wantStatusCode int
	}{
		{
			name:           "GET request",
			method:         http.MethodGet,
			path:           "/api/v1/events",
			wantStatusCode: http.StatusOK,
		},
		{
			name:           "POST request",
			method:         http.MethodPost,
			path:           "/api/v1/events",
			wantStatusCode: http.StatusCreated,
		},
		{
			name:           "404 not found",
			method:         http.MethodGet,
			path:           "/nonexistent",
			wantStatusCode: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create test handler that returns the expected status
			testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.wantStatusCode)
				w.Write([]byte("test response"))
			})

			// Wrap with logging middleware
			handler := Logging(logger)(testHandler)

			req := httptest.NewRequest(tt.method, tt.path, nil)
			req.Header.Set("User-Agent", "test-agent")

			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			// Check status code
			if rec.Code != tt.wantStatusCode {
				t.Errorf("status code = %d, want %d", rec.Code, tt.wantStatusCode)
			}
		})
	}
}

func TestLogging_WithoutRequestID(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handler := Logging(logger)(testHandler)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()

	// Should not panic without request ID
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status code = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestLogging_TracksResponseMetrics(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	responseBody := "Hello, World!"
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(responseBody))
	})

	handler := Logging(logger)(testHandler)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	// Verify response was written correctly
	if rec.Body.String() != responseBody {
		t.Errorf("response body = %s, want %s", rec.Body.String(), responseBody)
	}
}

func TestLogging_PreservesHeaders(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Custom-Header", "test-value")
		w.WriteHeader(http.StatusOK)
	})

	handler := Logging(logger)(testHandler)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	// Check custom header is preserved
	if rec.Header().Get("X-Custom-Header") != "test-value" {
		t.Error("Custom header not preserved through logging middleware")
	}
}

func TestLogging_HandlesMultipleWrites(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("part1"))
		w.Write([]byte("part2"))
		w.Write([]byte("part3"))
	})

	handler := Logging(logger)(testHandler)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	expected := "part1part2part3"
	if rec.Body.String() != expected {
		t.Errorf("response body = %s, want %s", rec.Body.String(), expected)
	}
}

func BenchmarkLogging(b *testing.B) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("test"))
	})

	handler := Logging(logger)(testHandler)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
	}
}

func BenchmarkLoggingParallel(b *testing.B) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("test"))
	})

	handler := Logging(logger)(testHandler)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)

		for pb.Next() {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
		}
	})
}
