// CachedClient wraps a Client with an in-memory TTL+LRU cache. Repeated
// requests for the same location within the TTL return the cached result
// without hitting the Open-Meteo API again. The cache is bounded: when
// MaxEntries is reached, the least recently used entry is evicted.
package weather

import (
	"container/list"
	"context"
	"fmt"
	"sync"
	"time"
)

// DefaultCacheTTL is how long a weather result is kept before a fresh fetch.
const DefaultCacheTTL = 10 * time.Minute

// DefaultMaxEntries bounds the cache size. At 16 bytes per key plus the
// Current value, 1000 entries cost well under 1 MB.
const DefaultMaxEntries = 1000

type cacheKey struct {
	kind string // "coords" or "city"
	id   string
}

type cacheEntry struct {
	key       cacheKey
	value     Current
	expiresAt time.Time
}

// CachedClient is a Client decorator with a bounded TTL+LRU cache.
type CachedClient struct {
	inner      *Client
	ttl        time.Duration
	maxEntries int

	mu      sync.Mutex
	entries map[cacheKey]*list.Element
	lru     *list.List // front = most recently used
	now     func() time.Time // for tests
}

// NewCached wraps inner with a TTL+LRU cache. ttl <= 0 uses DefaultCacheTTL;
// maxEntries <= 0 uses DefaultMaxEntries.
func NewCached(inner *Client, ttl time.Duration, maxEntries int) *CachedClient {
	if ttl <= 0 {
		ttl = DefaultCacheTTL
	}
	if maxEntries <= 0 {
		maxEntries = DefaultMaxEntries
	}
	return &CachedClient{
		inner:      inner,
		ttl:        ttl,
		maxEntries: maxEntries,
		entries:    make(map[cacheKey]*list.Element),
		lru:        list.New(),
		now:        time.Now,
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
	el, ok := c.entries[key]
	if !ok {
		return Current{}, false
	}
	entry := el.Value.(*cacheEntry)
	if c.now().After(entry.expiresAt) {
		c.removeElement(el)
		return Current{}, false
	}
	c.lru.MoveToFront(el)
	return entry.value, true
}

func (c *CachedClient) put(key cacheKey, value Current) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.entries[key]; ok {
		el.Value.(*cacheEntry).value = value
		el.Value.(*cacheEntry).expiresAt = c.now().Add(c.ttl)
		c.lru.MoveToFront(el)
		return
	}
	el := c.lru.PushFront(&cacheEntry{key: key, value: value, expiresAt: c.now().Add(c.ttl)})
	c.entries[key] = el
	for c.lru.Len() > c.maxEntries {
		c.removeElement(c.lru.Back())
	}
}

func (c *CachedClient) removeElement(el *list.Element) {
	c.lru.Remove(el)
	delete(c.entries, el.Value.(*cacheEntry).key)
}

// Size returns the number of cached entries (for tests/monitoring).
func (c *CachedClient) Size() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.entries)
}

// MaxEntries returns the configured cache bound.
func (c *CachedClient) MaxEntries() int {
	return c.maxEntries
}
