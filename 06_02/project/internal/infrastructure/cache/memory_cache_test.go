package cache

import (
	"testing"
	"time"
)

func TestNewMemoryCache(t *testing.T) {
	cache := NewMemoryCache()

	if cache == nil {
		t.Error("NewMemoryCache() returned nil")
	}

	if cache.items == nil {
		t.Error("NewMemoryCache() items map is nil")
	}
}

func TestMemoryCache_SetAndGet(t *testing.T) {
	cache := NewMemoryCache()

	tests := []struct {
		name  string
		key   string
		value interface{}
		ttl   time.Duration
	}{
		{
			name:  "string value",
			key:   "test_string",
			value: "hello world",
			ttl:   time.Hour,
		},
		{
			name:  "integer value",
			key:   "test_int",
			value: 42,
			ttl:   time.Hour,
		},
		{
			name:  "struct value",
			key:   "test_struct",
			value: struct{ Name string }{Name: "test"},
			ttl:   time.Hour,
		},
		{
			name:  "slice value",
			key:   "test_slice",
			value: []string{"a", "b", "c"},
			ttl:   time.Hour,
		},
		{
			name:  "no expiration",
			key:   "test_no_ttl",
			value: "永久保存",
			ttl:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cache.Set(tt.key, tt.value, tt.ttl)

			got, found := cache.Get(tt.key)
			if !found {
				t.Errorf("Get(%s) not found", tt.key)
				return
			}

			// Compare values based on type
			switch v := tt.value.(type) {
			case string:
				if got.(string) != v {
					t.Errorf("Get(%s) = %v, want %v", tt.key, got, v)
				}
			case int:
				if got.(int) != v {
					t.Errorf("Get(%s) = %v, want %v", tt.key, got, v)
				}
			}
		})
	}
}

func TestMemoryCache_GetNonExistent(t *testing.T) {
	cache := NewMemoryCache()

	_, found := cache.Get("nonexistent")
	if found {
		t.Error("Get(nonexistent) should not be found")
	}
}

func TestMemoryCache_Expiration(t *testing.T) {
	cache := NewMemoryCache()

	// Set value with very short TTL
	cache.Set("test_expire", "will expire", 10*time.Millisecond)

	// Should be available immediately
	_, found := cache.Get("test_expire")
	if !found {
		t.Error("Value should be found immediately after setting")
	}

	// Wait for expiration
	time.Sleep(50 * time.Millisecond)

	// Should be expired
	_, found = cache.Get("test_expire")
	if found {
		t.Error("Value should be expired")
	}
}

func TestMemoryCache_Delete(t *testing.T) {
	cache := NewMemoryCache()

	cache.Set("test_delete", "value", time.Hour)

	// Verify it exists
	_, found := cache.Get("test_delete")
	if !found {
		t.Error("Value should exist before deletion")
	}

	// Delete it
	cache.Delete("test_delete")

	// Verify it's gone
	_, found = cache.Get("test_delete")
	if found {
		t.Error("Value should not exist after deletion")
	}
}

func TestMemoryCache_DeleteNonExistent(t *testing.T) {
	cache := NewMemoryCache()

	// Should not panic
	cache.Delete("nonexistent")
}

func TestMemoryCache_Clear(t *testing.T) {
	cache := NewMemoryCache()

	// Add multiple items
	cache.Set("key1", "value1", time.Hour)
	cache.Set("key2", "value2", time.Hour)
	cache.Set("key3", "value3", time.Hour)

	// Verify they exist
	if cache.Size() != 3 {
		t.Errorf("Cache size = %d, want 3", cache.Size())
	}

	// Clear cache
	cache.Clear()

	// Verify cache is empty
	if cache.Size() != 0 {
		t.Errorf("Cache size after Clear() = %d, want 0", cache.Size())
	}

	// Verify items don't exist
	_, found1 := cache.Get("key1")
	_, found2 := cache.Get("key2")
	_, found3 := cache.Get("key3")

	if found1 || found2 || found3 {
		t.Error("Items should not exist after Clear()")
	}
}

func TestMemoryCache_Size(t *testing.T) {
	cache := NewMemoryCache()

	tests := []struct {
		name     string
		setup    func()
		wantSize int
	}{
		{
			name:     "empty cache",
			setup:    func() {},
			wantSize: 0,
		},
		{
			name: "one item",
			setup: func() {
				cache.Set("key1", "value1", time.Hour)
			},
			wantSize: 1,
		},
		{
			name: "multiple items",
			setup: func() {
				cache.Set("key2", "value2", time.Hour)
				cache.Set("key3", "value3", time.Hour)
			},
			wantSize: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.name == "empty cache" {
				cache.Clear()
			}
			tt.setup()
			if got := cache.Size(); got != tt.wantSize {
				t.Errorf("Size() = %d, want %d", got, tt.wantSize)
			}
		})
	}
}

func TestMemoryCache_UpdateValue(t *testing.T) {
	cache := NewMemoryCache()

	// Set initial value
	cache.Set("update_test", "initial", time.Hour)

	value, found := cache.Get("update_test")
	if !found || value.(string) != "initial" {
		t.Error("Initial value should be 'initial'")
	}

	// Update value
	cache.Set("update_test", "updated", time.Hour)

	value, found = cache.Get("update_test")
	if !found || value.(string) != "updated" {
		t.Error("Value should be updated to 'updated'")
	}
}

func TestMemoryCache_ConcurrentAccess(t *testing.T) {
	cache := NewMemoryCache()

	// Test concurrent writes
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func(val int) {
			cache.Set("concurrent", val, time.Hour)
			done <- true
		}(i)
	}

	// Wait for all writes
	for i := 0; i < 10; i++ {
		<-done
	}

	// Verify cache still works
	_, found := cache.Get("concurrent")
	if !found {
		t.Error("Value should exist after concurrent writes")
	}

	// Test concurrent reads
	for i := 0; i < 10; i++ {
		go func() {
			cache.Get("concurrent")
			done <- true
		}()
	}

	// Wait for all reads
	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestMemoryCache_ZeroTTL(t *testing.T) {
	cache := NewMemoryCache()

	cache.Set("no_expire", "永久", 0)

	// Wait a bit
	time.Sleep(10 * time.Millisecond)

	value, found := cache.Get("no_expire")
	if !found {
		t.Error("Value with zero TTL should not expire")
	}

	if value.(string) != "永久" {
		t.Errorf("Value = %v, want '永久'", value)
	}
}

func TestMemoryCache_cleanup(t *testing.T) {
	cache := NewMemoryCache()

	// Add items with short TTL
	cache.Set("expire1", "value1", 10*time.Millisecond)
	cache.Set("expire2", "value2", 10*time.Millisecond)
	cache.Set("keep", "value3", time.Hour)

	// Wait for expiration
	time.Sleep(50 * time.Millisecond)

	// Manually trigger cleanup
	cache.cleanup()

	// Expired items should be gone
	_, found1 := cache.Get("expire1")
	_, found2 := cache.Get("expire2")

	if found1 || found2 {
		t.Error("Expired items should be removed by cleanup")
	}

	// Non-expired item should still exist
	_, found3 := cache.Get("keep")
	if !found3 {
		t.Error("Non-expired item should still exist after cleanup")
	}
}

func BenchmarkMemoryCache_Set(b *testing.B) {
	cache := NewMemoryCache()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cache.Set("benchmark_key", i, time.Hour)
	}
}

func BenchmarkMemoryCache_Get(b *testing.B) {
	cache := NewMemoryCache()
	cache.Set("benchmark_key", "value", time.Hour)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cache.Get("benchmark_key")
	}
}

func BenchmarkMemoryCache_SetParallel(b *testing.B) {
	cache := NewMemoryCache()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			cache.Set("benchmark_key", i, time.Hour)
			i++
		}
	})
}

func BenchmarkMemoryCache_GetParallel(b *testing.B) {
	cache := NewMemoryCache()
	cache.Set("benchmark_key", "value", time.Hour)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			cache.Get("benchmark_key")
		}
	})
}
