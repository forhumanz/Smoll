// Package ratelimit throttles clients with token buckets. A Limiter keeps one
// bucket per client and class, refilled at a fixed rate; a client may make up to
// the bucket size of requests back to back. Buckets live in memory, so each API
// instance enforces its own limits: a deployment with several instances limits
// each client per instance, not across the fleet.
package ratelimit

import (
	"fmt"
	"math"
	"sync"
	"time"
)

// Class is a kind of request with its own policy and token bucket. Reads and
// writes have separate buckets, so a client cannot spend read tokens on writes.
type Class int

const (
	// Read covers requests that only read data (GET, HEAD, OPTIONS).
	Read Class = iota
	// Write covers requests that change data or may call the LLM (POST, PUT,
	// PATCH, DELETE). An unknown class is treated as Write, the strictest.
	Write
)

// String returns the class name used in the internal bucket key.
func (c Class) String() string {
	if c == Read {
		return "read"
	}
	return "write"
}

// Policy is one token-bucket policy: Burst requests may be made back to back,
// then requests are admitted at RPS per second.
type Policy struct {
	// RPS is the sustained number of requests per second.
	RPS float64
	// Burst is the number of requests a client may make back to back.
	Burst int
}

// Config holds the limits of a Limiter.
type Config struct {
	// Read is the policy of read requests.
	Read Policy
	// Write is the policy of write requests.
	Write Policy
	// IdleTTL is how long a client bucket is kept after its last request.
	IdleTTL time.Duration
	// SweepInterval is the minimum time between two sweeps of idle buckets.
	SweepInterval time.Duration
	// MaxKeys caps the number of tracked client buckets. At the cap, a client
	// not seen yet is refused until a sweep removes an idle bucket.
	MaxKeys int
}

// DefaultConfig returns the limits used by the API: 20 read requests per second
// with a burst of 40, and 2 writes per second with a burst of 5. Writes are
// stricter because a decision may call the LLM.
func DefaultConfig() Config {
	return Config{
		Read:          Policy{RPS: 20, Burst: 40},
		Write:         Policy{RPS: 2, Burst: 5},
		IdleTTL:       10 * time.Minute,
		SweepInterval: time.Minute,
		MaxKeys:       100_000,
	}
}

// Result is the outcome of one Allow call.
type Result struct {
	// Allowed reports whether the request may proceed.
	Allowed bool
	// Remaining is the number of whole tokens left after the request.
	Remaining int
	// RetryAfter is how long the client should wait before retrying. It is set
	// only when Allowed is false.
	RetryAfter time.Duration
}

// Limiter applies the token-bucket policies of Config. It is safe for
// concurrent use.
type Limiter struct {
	cfg     Config
	clock   func() time.Time
	mu      sync.Mutex
	buckets map[string]*bucket
	// lastSweep is the time of the previous sweep of idle buckets.
	lastSweep time.Time
}

// bucket is the token state of one client and class. last is the time of the
// last refill, or of the bucket creation.
type bucket struct {
	tokens float64
	last   time.Time
}

// New validates cfg and returns an empty Limiter.
func New(cfg Config) (*Limiter, error) {
	if err := cfg.Read.validate("read policy"); err != nil {
		return nil, err
	}
	if err := cfg.Write.validate("write policy"); err != nil {
		return nil, err
	}
	if cfg.IdleTTL <= 0 {
		return nil, fmt.Errorf("idle ttl must be positive, got %s", cfg.IdleTTL)
	}
	if cfg.SweepInterval <= 0 {
		return nil, fmt.Errorf("sweep interval must be positive, got %s", cfg.SweepInterval)
	}
	if cfg.MaxKeys < 1 {
		return nil, fmt.Errorf("max keys must be at least 1, got %d", cfg.MaxKeys)
	}
	return &Limiter{
		cfg:     cfg,
		clock:   time.Now,
		buckets: make(map[string]*bucket),
	}, nil
}

// validate rejects policies that would never admit a request or divide by zero.
func (p Policy) validate(name string) error {
	if math.IsNaN(p.RPS) || math.IsInf(p.RPS, 0) || p.RPS <= 0 {
		return fmt.Errorf("%s: rps must be a positive number, got %v", name, p.RPS)
	}
	if p.Burst < 1 {
		return fmt.Errorf("%s: burst must be at least 1, got %d", name, p.Burst)
	}
	return nil
}

// Allow reports whether a request of class from the client key may proceed, and
// consumes one token when it does. Key must identify the client; empty keys are
// all counted as one anonymous client.
func (l *Limiter) Allow(key string, class Class) Result {
	if key == "" {
		key = "unknown"
	}
	policy := l.cfg.Write
	if class == Read {
		policy = l.cfg.Read
	}
	bucketKey := class.String() + "\x00" + key

	now := l.clock()
	l.mu.Lock()
	defer l.mu.Unlock()

	l.sweepLocked(now)

	b, exists := l.buckets[bucketKey]
	if !exists {
		if len(l.buckets) >= l.cfg.MaxKeys {
			return Result{RetryAfter: l.cfg.SweepInterval}
		}
		b = &bucket{tokens: float64(policy.Burst), last: now}
		l.buckets[bucketKey] = b
	} else if elapsed := now.Sub(b.last); elapsed > 0 {
		b.tokens = math.Min(float64(policy.Burst), b.tokens+elapsed.Seconds()*policy.RPS)
		b.last = now
	}

	if b.tokens < 1 {
		wait := time.Duration(math.Ceil((1 - b.tokens) / policy.RPS * float64(time.Second)))
		return Result{RetryAfter: wait}
	}
	b.tokens--
	return Result{Allowed: true, Remaining: int(math.Floor(b.tokens))}
}

// sweepLocked removes the buckets idle for longer than IdleTTL. It runs at most
// once per SweepInterval, so the map does not grow without bound. l.mu must be
// held.
func (l *Limiter) sweepLocked(now time.Time) {
	if now.Sub(l.lastSweep) < l.cfg.SweepInterval {
		return
	}
	l.lastSweep = now
	for key, b := range l.buckets {
		if now.Sub(b.last) > l.cfg.IdleTTL {
			delete(l.buckets, key)
		}
	}
}
