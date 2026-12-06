package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func newTestCachedClient(t *testing.T, ttl time.Duration, maxEntries int) (*CachedClient, *atomic.Int32) {
	t.Helper()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"current": map[string]any{
				"temperature_2m": 20.0,
				"weather_code":   0,
				"wind_speed_10m": 10.0,
			},
		})
	}))
	t.Cleanup(server.Close)
	inner := New(server.Client(), server.URL)
	return NewCached(inner, ttl, maxEntries), &calls
}

func TestCachedClientCachesCoords(t *testing.T) {
	cached, calls := newTestCachedClient(t, 10*time.Minute, 100)

	first, err := cached.FetchByCoords(context.Background(), 48.8566, 2.3522)
	if err != nil {
		t.Fatalf("first fetch: %v", err)
	}
	second, err := cached.FetchByCoords(context.Background(), 48.8566, 2.3522)
	if err != nil {
		t.Fatalf("second fetch: %v", err)
	}

	if calls.Load() != 1 {
		t.Errorf("API calls = %d, want 1 (cached)", calls.Load())
	}
	if first.Condition != second.Condition {
		t.Errorf("cached condition = %s, want %s", second.Condition, first.Condition)
	}
	if cached.Size() != 1 {
		t.Errorf("cache size = %d, want 1", cached.Size())
	}
}

func TestCachedClientDifferentCoordsNotCached(t *testing.T) {
	cached, calls := newTestCachedClient(t, 10*time.Minute, 100)

	cached.FetchByCoords(context.Background(), 48.8566, 2.3522)
	cached.FetchByCoords(context.Background(), 40.7128, -74.0060)

	if calls.Load() != 2 {
		t.Errorf("API calls = %d, want 2 (different coords)", calls.Load())
	}
}

func TestCachedClientExpiresAfterTTL(t *testing.T) {
	cached, calls := newTestCachedClient(t, 50*time.Millisecond, 100)

	cached.FetchByCoords(context.Background(), 48.8566, 2.3522)
	time.Sleep(60 * time.Millisecond)
	cached.FetchByCoords(context.Background(), 48.8566, 2.3522)

	if calls.Load() != 2 {
		t.Errorf("API calls = %d, want 2 (expired)", calls.Load())
	}
}

func TestCachedClientEvictsLRUWhenFull(t *testing.T) {
	cached, calls := newTestCachedClient(t, 10*time.Minute, 3)

	// Fill cache with 3 entries.
	cached.FetchByCoords(context.Background(), 1, 1)
	cached.FetchByCoords(context.Background(), 2, 2)
	cached.FetchByCoords(context.Background(), 3, 3)
	if cached.Size() != 3 {
		t.Fatalf("size = %d, want 3", cached.Size())
	}

	// Access (1,1) to make it most recently used.
	cached.FetchByCoords(context.Background(), 1, 1)

	// Insert a 4th entry: should evict (2,2) (least recently used).
	cached.FetchByCoords(context.Background(), 4, 4)
	if cached.Size() != 3 {
		t.Errorf("size = %d, want 3 after eviction", cached.Size())
	}

	// (1,1) and (3,3) and (4,4) should still be cached → 3 calls total so far + 1 for (2,2) refetch.
	cached.FetchByCoords(context.Background(), 1, 1) // cached
	cached.FetchByCoords(context.Background(), 3, 3) // cached
	cached.FetchByCoords(context.Background(), 4, 4) // cached
	if calls.Load() != 4 {
		t.Errorf("calls = %d, want 4 (3 initial + 1 new, rest cached)", calls.Load())
	}

	// (2,2) was evicted → refetch.
	cached.FetchByCoords(context.Background(), 2, 2)
	if calls.Load() != 5 {
		t.Errorf("calls = %d, want 5 (2,2 was evicted)", calls.Load())
	}
}

func TestCachedClientDefaultTTL(t *testing.T) {
	inner := New(nil, "")
	cached := NewCached(inner, 0, 0)
	if cached.ttl != DefaultCacheTTL {
		t.Errorf("ttl = %v, want %v", cached.ttl, DefaultCacheTTL)
	}
	if cached.maxEntries != DefaultMaxEntries {
		t.Errorf("maxEntries = %d, want %d", cached.maxEntries, DefaultMaxEntries)
	}
}

func TestCachedClientUpdateExistingKey(t *testing.T) {
	cached, calls := newTestCachedClient(t, 10*time.Minute, 10)

	cached.FetchByCoords(context.Background(), 48.8566, 2.3522)
	// Force expiry by manipulating the clock.
	origNow := cached.now
	cached.now = func() time.Time { return origNow().Add(11 * time.Minute) }
	cached.FetchByCoords(context.Background(), 48.8566, 2.3522)
	cached.now = origNow

	if calls.Load() != 2 {
		t.Errorf("calls = %d, want 2 (expired then refetched)", calls.Load())
	}
	if cached.Size() != 1 {
		t.Errorf("size = %d, want 1 (key updated, not duplicated)", cached.Size())
	}
}

func ExampleCachedClient() {
	inner := New(nil, "")
	cached := NewCached(inner, 0, 0)
	fmt.Println(cached.MaxEntries() > 0)
	// Output: true
}
