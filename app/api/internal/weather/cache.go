// CachedClient wraps a Client with an in-memory TTL cache. Repeated requests
// for the same location within the TTL return the cached result without
// hitting the Open-Meteo API again.
package weather

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// DefaultCacheTTL is how long a weather result is kept before a fresh fetch.
const DefaultCacheTTL = 10 * time.Minute

type cacheKey struct {
	kind string // "coords" or "city"
	id   string
}

type cacheEntry struct {
	value     Current
	expiresAt time.Time
}

// CachedClient is a Client decorator with a TTL cache.
type CachedClient struct {
	inner *Client
	ttl   time.Duration

	mu      sync.Mutex
	entries map[cacheKey]cacheEntry
	now     func() time.Time // for tests
}

// NewCached wraps inner with a TTL cache. ttl <= 0 uses DefaultCacheTTL.
func NewCached(inner *Client, ttl time.Duration) *CachedClient {
	if ttl <= 0 {
		ttl = DefaultCacheTTL
	}
	return &CachedClient{
		inner:   inner,
		ttl:     ttl,
		entries: make(map[cacheKey]cacheEntry),
		now:     time.Now,
	}
}

// FetchByCoords returns cached weather when fresh, otherwise fetches and caches.
func (c *CachedClient) FetchByCoords(ctx context.Context, lat, lon float64) (Current, error) {
	key := cacheKey{kind: "coords", id: fmt.Sprintf("%.4f,%.4f", lat, lon)}
	if cached, ok := c.get(key); ok {
		return cached, nil
	}
	current, err := c.inner.FetchByCoords(ctx, lat, lon)
	if err != nil {
		return Current{}, err
	}
	c.put(key, current)
	return current, nil
}

// FetchByCity returns cached weather when fresh, otherwise geocodes, fetches and caches.
func (c *CachedClient) FetchByCity(ctx context.Context, city string) (Current, error) {
	key := cacheKey{kind: "city", id: city}
	if cached, ok := c.get(key); ok {
		return cached, nil
	}
	current, err := c.inner.FetchByCity(ctx, city)
	if err != nil {
		return Current{}, err
	}
	c.put(key, current)
	return current, nil
}

func (c *CachedClient) get(key cacheKey) (Current, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	if !ok || c.now().After(entry.expiresAt) {
		if ok {
			delete(c.entries, key)
		}
		return Current{}, false
	}
	return entry.value, true
}

func (c *CachedClient) put(key cacheKey, value Current) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = cacheEntry{value: value, expiresAt: c.now().Add(c.ttl)}
}

// Size returns the number of cached entries (for tests/monitoring).
func (c *CachedClient) Size() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.entries)
}
