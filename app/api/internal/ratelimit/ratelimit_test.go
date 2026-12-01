package ratelimit

import (
	"math"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// fakeClock is a controllable clock for the limiter.
type fakeClock struct {
	now time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Date(2026, time.November, 28, 12, 0, 0, 0, time.UTC)}
}

func (c *fakeClock) Now() time.Time { return c.now }

func (c *fakeClock) Advance(d time.Duration) { c.now = c.now.Add(d) }

// newTestLimiter returns a limiter with a controlled clock.
func newTestLimiter(t *testing.T, cfg Config) (*Limiter, *fakeClock) {
	t.Helper()
	limiter, err := New(cfg)
	if err != nil {
		t.Fatalf("New() unexpected error: %v", err)
	}
	clock := newFakeClock()
	limiter.clock = clock.Now
	return limiter, clock
}

func testConfig() Config {
	return Config{
		Read:          Policy{RPS: 20, Burst: 40},
		Write:         Policy{RPS: 2, Burst: 5},
		IdleTTL:       10 * time.Minute,
		SweepInterval: time.Minute,
		MaxKeys:       100,
	}
}

func TestBurstThenRefill(t *testing.T) {
	cfg := testConfig()
	cfg.Read = Policy{RPS: 2, Burst: 2}
	limiter, clock := newTestLimiter(t, cfg)

	if got := limiter.Allow("client", Read); !got.Allowed || got.Remaining != 1 {
		t.Fatalf("first allow = %+v, want allowed with 1 token left", got)
	}
	if got := limiter.Allow("client", Read); !got.Allowed || got.Remaining != 0 {
		t.Fatalf("second allow = %+v, want allowed with no token left", got)
	}
	denied := limiter.Allow("client", Read)
	if denied.Allowed {
		t.Fatalf("third allow = %+v, want denied", denied)
	}
	if want := 500 * time.Millisecond; denied.RetryAfter != want {
		t.Fatalf("retry after = %s, want %s", denied.RetryAfter, want)
	}

	// Half a second refills one token at 2 rps.
	clock.Advance(500 * time.Millisecond)
	if got := limiter.Allow("client", Read); !got.Allowed {
		t.Fatalf("allow after refill = %+v, want allowed", got)
	}
	if got := limiter.Allow("client", Read); got.Allowed {
		t.Fatalf("allow without token = %+v, want denied", got)
	}

	// A long wait refills at most Burst tokens.
	clock.Advance(10 * time.Second)
	for i := 0; i < 2; i++ {
		if got := limiter.Allow("client", Read); !got.Allowed {
			t.Fatalf("allow %d after long wait = %+v, want allowed", i, got)
		}
	}
	if got := limiter.Allow("client", Read); got.Allowed {
		t.Fatalf("allow over burst = %+v, want denied", got)
	}
}

func TestPartialRefillRetryAfter(t *testing.T) {
	cfg := testConfig()
	cfg.Read = Policy{RPS: 2, Burst: 1}
	limiter, clock := newTestLimiter(t, cfg)

	if got := limiter.Allow("client", Read); !got.Allowed {
		t.Fatalf("first allow = %+v, want allowed", got)
	}
	clock.Advance(100 * time.Millisecond) // refills 0.2 token.
	denied := limiter.Allow("client", Read)
	if denied.Allowed {
		t.Fatalf("allow = %+v, want denied", denied)
	}
	if want := 400 * time.Millisecond; denied.RetryAfter != want {
		t.Fatalf("retry after = %s, want %s", denied.RetryAfter, want)
	}
}

func TestClassesHaveSeparateBuckets(t *testing.T) {
	cfg := testConfig()
	cfg.Read = Policy{RPS: 1, Burst: 10}
	cfg.Write = Policy{RPS: 1, Burst: 1}
	limiter, _ := newTestLimiter(t, cfg)

	if got := limiter.Allow("client", Write); !got.Allowed {
		t.Fatalf("first write = %+v, want allowed", got)
	}
	if got := limiter.Allow("client", Write); got.Allowed {
		t.Fatalf("second write = %+v, want denied", got)
	}
	// The write budget being empty must not consume the read budget.
	if got := limiter.Allow("client", Read); !got.Allowed {
		t.Fatalf("read after exhausted writes = %+v, want allowed", got)
	}
}

func TestClientsAreIndependent(t *testing.T) {
	cfg := testConfig()
	cfg.Read = Policy{RPS: 1, Burst: 1}
	limiter, _ := newTestLimiter(t, cfg)

	if got := limiter.Allow("alice", Read); !got.Allowed {
		t.Fatalf("alice = %+v, want allowed", got)
	}
	if got := limiter.Allow("bob", Read); !got.Allowed {
		t.Fatalf("bob = %+v, want allowed", got)
	}
	if got := limiter.Allow("alice", Read); got.Allowed {
		t.Fatalf("second alice = %+v, want denied", got)
	}
}

func TestRemainingCountsWholeTokens(t *testing.T) {
	cfg := testConfig()
	cfg.Read = Policy{RPS: 1, Burst: 3}
	limiter, clock := newTestLimiter(t, cfg)

	for want := 2; want >= 0; want-- {
		if got := limiter.Allow("client", Read); !got.Allowed || got.Remaining != want {
			t.Fatalf("allow = %+v, want allowed with %d remaining", got, want)
		}
	}
	// 0.5 token is not a whole request.
	clock.Advance(500 * time.Millisecond)
	if got := limiter.Allow("client", Read); got.Allowed {
		t.Fatalf("allow with half a token = %+v, want denied", got)
	}
}

func TestIdleBucketsAreSwept(t *testing.T) {
	cfg := testConfig()
	cfg.Read = Policy{RPS: 1, Burst: 1}
	cfg.IdleTTL = time.Minute
	cfg.SweepInterval = 10 * time.Second
	limiter, clock := newTestLimiter(t, cfg)

	limiter.Allow("idle", Read)
	clock.Advance(59 * time.Second)
	limiter.Allow("idle", Read) // Refreshes the bucket.
	if len(limiter.buckets) != 1 {
		t.Fatalf("buckets = %d, want 1", len(limiter.buckets))
	}

	clock.Advance(61 * time.Second)
	limiter.Allow("active", Read) // The sweep removes the idle bucket.
	if len(limiter.buckets) != 1 {
		t.Fatalf("buckets after sweep = %d, want 1", len(limiter.buckets))
	}
	if _, ok := limiter.buckets["read\x00idle"]; ok {
		t.Fatal("idle bucket was not removed")
	}
}

func TestMaxKeysRefusesNewClients(t *testing.T) {
	cfg := testConfig()
	cfg.Read = Policy{RPS: 1, Burst: 1}
	cfg.IdleTTL = 30 * time.Second
	cfg.SweepInterval = 10 * time.Second
	cfg.MaxKeys = 1
	limiter, clock := newTestLimiter(t, cfg)

	if got := limiter.Allow("alice", Read); !got.Allowed {
		t.Fatalf("alice = %+v, want allowed", got)
	}
	if got := limiter.Allow("alice", Read); got.Allowed {
		t.Fatalf("alice over burst = %+v, want denied", got)
	}
	refused := limiter.Allow("bob", Read)
	if refused.Allowed {
		t.Fatalf("bob at max keys = %+v, want denied", refused)
	}
	if refused.RetryAfter != cfg.SweepInterval {
		t.Fatalf("retry after = %s, want sweep interval %s", refused.RetryAfter, cfg.SweepInterval)
	}
	if len(limiter.buckets) > cfg.MaxKeys {
		t.Fatalf("buckets = %d, want at most %d", len(limiter.buckets), cfg.MaxKeys)
	}

	// Once alice is idle long enough, the sweep frees a slot for bob.
	clock.Advance(41 * time.Second)
	if got := limiter.Allow("bob", Read); !got.Allowed {
		t.Fatalf("bob after sweep = %+v, want allowed", got)
	}
}

func TestConcurrentAllow(t *testing.T) {
	cfg := testConfig()
	cfg.Read = Policy{RPS: 1, Burst: 7}
	limiter, _ := newTestLimiter(t, cfg)

	const goroutines = 50
	var allowed atomic.Int64
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			if limiter.Allow("client", Read).Allowed {
				allowed.Add(1)
			}
		}()
	}
	wg.Wait()

	if got := allowed.Load(); got != 7 {
		t.Fatalf("allowed = %d, want exactly the burst of 7", got)
	}
}

func TestEmptyKeyIsOneAnonymousClient(t *testing.T) {
	cfg := testConfig()
	cfg.Read = Policy{RPS: 1, Burst: 1}
	limiter, _ := newTestLimiter(t, cfg)

	if got := limiter.Allow("", Read); !got.Allowed {
		t.Fatalf("first anonymous = %+v, want allowed", got)
	}
	if got := limiter.Allow("", Read); got.Allowed {
		t.Fatalf("second anonymous = %+v, want denied", got)
	}
}

func TestNewRejectsInvalidConfig(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Config)
	}{
		{name: "zero read rps", mutate: func(c *Config) { c.Read.RPS = 0 }},
		{name: "negative read rps", mutate: func(c *Config) { c.Read.RPS = -1 }},
		{name: "infinite read rps", mutate: func(c *Config) { c.Read.RPS = math.Inf(1) }},
		{name: "nan write rps", mutate: func(c *Config) { c.Write.RPS = math.NaN() }},
		{name: "zero burst", mutate: func(c *Config) { c.Write.Burst = 0 }},
		{name: "zero idle ttl", mutate: func(c *Config) { c.IdleTTL = 0 }},
		{name: "zero sweep interval", mutate: func(c *Config) { c.SweepInterval = 0 }},
		{name: "zero max keys", mutate: func(c *Config) { c.MaxKeys = 0 }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := testConfig()
			tt.mutate(&cfg)
			if _, err := New(cfg); err == nil {
				t.Fatal("New() error = nil, want an error")
			}
		})
	}
}

func TestNewAcceptsDefaultConfig(t *testing.T) {
	if _, err := New(DefaultConfig()); err != nil {
		t.Fatalf("New(DefaultConfig()) unexpected error: %v", err)
	}
}
