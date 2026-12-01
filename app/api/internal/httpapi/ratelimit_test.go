package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/forhumanz/smoll/app/api/internal/contracts"
	"github.com/forhumanz/smoll/app/api/internal/ratelimit"
	"github.com/forhumanz/smoll/app/api/internal/store"
)

// newLimitedRouter returns a router with a limiter built from cfg.
func newLimitedRouter(t *testing.T, cfg ratelimit.Config, trustProxy bool, origins []string) http.Handler {
	t.Helper()
	limiter, err := ratelimit.New(cfg)
	if err != nil {
		t.Fatalf("ratelimit.New() unexpected error: %v", err)
	}
	return NewRouter(Deps{
		Store:          store.NewMemory(),
		DemoMode:       true,
		AllowedOrigins: origins,
		RateLimit:      limiter,
		TrustProxy:     trustProxy,
	})
}

func rateLimitTestConfig() ratelimit.Config {
	return ratelimit.Config{
		Read:          ratelimit.Policy{RPS: 100, Burst: 100},
		Write:         ratelimit.Policy{RPS: 100, Burst: 100},
		IdleTTL:       time.Minute,
		SweepInterval: time.Second,
		MaxKeys:       100,
	}
}

// doFrom sends one request with a chosen socket address and headers.
func doFrom(router http.Handler, method, path, remoteAddr string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	req.RemoteAddr = remoteAddr
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestRateLimitedRequest(t *testing.T) {
	cfg := rateLimitTestConfig()
	cfg.Read = ratelimit.Policy{RPS: 1, Burst: 1}
	const origin = "http://localhost:3000"
	router := newLimitedRouter(t, cfg, false, []string{origin})

	first := doFrom(router, http.MethodGet, "/api/actions", "203.0.113.9:1111", map[string]string{"Origin": origin})
	if first.Code != http.StatusOK {
		t.Fatalf("first status = %d, want 200", first.Code)
	}
	if got := first.Header().Get("Access-Control-Allow-Origin"); got != origin {
		t.Fatalf("first CORS origin = %q, want %q", got, origin)
	}

	second := doFrom(router, http.MethodGet, "/api/actions", "203.0.113.9:2222", map[string]string{"Origin": origin})
	if second.Code != http.StatusTooManyRequests {
		t.Fatalf("second status = %d, want 429", second.Code)
	}
	if got := second.Header().Get("Retry-After"); got != "1" {
		t.Fatalf("Retry-After = %q, want \"1\"", got)
	}
	if got := second.Header().Get("Access-Control-Allow-Origin"); got != origin {
		t.Fatalf("CORS origin on 429 = %q, want %q", got, origin)
	}
	var apiErr contracts.APIError
	if err := json.NewDecoder(second.Body).Decode(&apiErr); err != nil {
		t.Fatalf("decode 429 body: %v", err)
	}
	if apiErr.Code != codeRateLimited {
		t.Fatalf("error code = %q, want %q", apiErr.Code, codeRateLimited)
	}
}

func TestRateLimitSeparatesReadsAndWrites(t *testing.T) {
	cfg := rateLimitTestConfig()
	cfg.Read = ratelimit.Policy{RPS: 100, Burst: 100}
	cfg.Write = ratelimit.Policy{RPS: 1, Burst: 1}
	router := newLimitedRouter(t, cfg, false, nil)
	const ip = "203.0.113.10:1111"

	if rec := doFrom(router, http.MethodPost, "/api/demo/reset", ip, nil); rec.Code != http.StatusOK {
		t.Fatalf("first write status = %d, want 200", rec.Code)
	}
	if rec := doFrom(router, http.MethodPost, "/api/demo/reset", ip, nil); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("second write status = %d, want 429", rec.Code)
	}
	// The exhausted write budget must not block reads from the same client.
	if rec := doFrom(router, http.MethodGet, "/api/actions", ip, nil); rec.Code != http.StatusOK {
		t.Fatalf("read status = %d, want 200", rec.Code)
	}
}

func TestRateLimitIsPerClient(t *testing.T) {
	cfg := rateLimitTestConfig()
	cfg.Read = ratelimit.Policy{RPS: 1, Burst: 1}
	router := newLimitedRouter(t, cfg, false, nil)

	if rec := doFrom(router, http.MethodGet, "/api/actions", "203.0.113.11:1111", nil); rec.Code != http.StatusOK {
		t.Fatalf("alice status = %d, want 200", rec.Code)
	}
	if rec := doFrom(router, http.MethodGet, "/api/actions", "203.0.113.12:1111", nil); rec.Code != http.StatusOK {
		t.Fatalf("bob status = %d, want 200", rec.Code)
	}
	if rec := doFrom(router, http.MethodGet, "/api/actions", "203.0.113.11:2222", nil); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("second alice status = %d, want 429", rec.Code)
	}
}

func TestRateLimitIgnoresForwardedHeaderUnlessTrusted(t *testing.T) {
	cfg := rateLimitTestConfig()
	cfg.Read = ratelimit.Policy{RPS: 1, Burst: 1}
	const ip = "203.0.113.13:1111"
	router := newLimitedRouter(t, cfg, false, nil)

	// Untrusted: a spoofed X-Forwarded-For must not create a new budget.
	if rec := doFrom(router, http.MethodGet, "/api/actions", ip, map[string]string{"X-Forwarded-For": "198.51.100.1"}); rec.Code != http.StatusOK {
		t.Fatalf("first status = %d, want 200", rec.Code)
	}
	if rec := doFrom(router, http.MethodGet, "/api/actions", ip, map[string]string{"X-Forwarded-For": "198.51.100.2"}); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("spoofed header status = %d, want 429", rec.Code)
	}
}

func TestRateLimitUsesForwardedHeaderWhenTrusted(t *testing.T) {
	cfg := rateLimitTestConfig()
	cfg.Read = ratelimit.Policy{RPS: 1, Burst: 1}
	router := newLimitedRouter(t, cfg, true, nil)
	const ip = "203.0.113.14:1111"

	// Two different forwarded clients behind the same socket get their own budget.
	if rec := doFrom(router, http.MethodGet, "/api/actions", ip, map[string]string{"X-Forwarded-For": "198.51.100.1"}); rec.Code != http.StatusOK {
		t.Fatalf("first status = %d, want 200", rec.Code)
	}
	if rec := doFrom(router, http.MethodGet, "/api/actions", ip, map[string]string{"X-Forwarded-For": "198.51.100.2"}); rec.Code != http.StatusOK {
		t.Fatalf("second status = %d, want 200", rec.Code)
	}
	if rec := doFrom(router, http.MethodGet, "/api/actions", ip, map[string]string{"X-Forwarded-For": "198.51.100.1"}); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("repeat status = %d, want 429", rec.Code)
	}
}

func TestRateLimitPrefersCloudflareHeader(t *testing.T) {
	cfg := rateLimitTestConfig()
	cfg.Read = ratelimit.Policy{RPS: 1, Burst: 1}
	router := newLimitedRouter(t, cfg, true, nil)

	headers := map[string]string{
		"CF-Connecting-IP": "203.0.113.20",
		"X-Forwarded-For":  "198.51.100.1",
	}
	if rec := doFrom(router, http.MethodGet, "/api/actions", "10.0.0.1:1111", headers); rec.Code != http.StatusOK {
		t.Fatalf("first status = %d, want 200", rec.Code)
	}
	// Same Cloudflare client with another proxy hop stays on the same budget.
	headers["X-Forwarded-For"] = "198.51.100.2"
	if rec := doFrom(router, http.MethodGet, "/api/actions", "10.0.0.2:1111", headers); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("second status = %d, want 429", rec.Code)
	}
}

func TestPreflightIsNotRateLimited(t *testing.T) {
	cfg := rateLimitTestConfig()
	cfg.Read = ratelimit.Policy{RPS: 1, Burst: 1}
	const origin = "http://localhost:3000"
	router := newLimitedRouter(t, cfg, false, []string{origin})
	const ip = "203.0.113.15:1111"

	if rec := doFrom(router, http.MethodGet, "/api/actions", ip, nil); rec.Code != http.StatusOK {
		t.Fatalf("read status = %d, want 200", rec.Code)
	}
	rec := doFrom(router, http.MethodOptions, "/api/decision", ip, map[string]string{"Origin": origin})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("preflight status = %d, want 204 even with an empty budget", rec.Code)
	}
}

func TestClientIP(t *testing.T) {
	tests := []struct {
		name       string
		remoteAddr string
		headers    map[string]string
		trustProxy bool
		want       string
	}{
		{
			name:       "socket address",
			remoteAddr: "192.0.2.10:1234",
			want:       "192.0.2.10",
		},
		{
			name:       "socket address without port",
			remoteAddr: "192.0.2.10",
			want:       "192.0.2.10",
		},
		{
			name:       "ipv6 socket address",
			remoteAddr: "[2001:db8::1]:1234",
			want:       "2001:db8::1",
		},
		{
			name:       "empty socket address",
			remoteAddr: "",
			want:       "unknown",
		},
		{
			name:       "forwarded header ignored by default",
			remoteAddr: "192.0.2.10:1234",
			headers:    map[string]string{"X-Forwarded-For": "198.51.100.7, 10.0.0.1"},
			want:       "192.0.2.10",
		},
		{
			name:       "first forwarded entry",
			remoteAddr: "192.0.2.10:1234",
			headers:    map[string]string{"X-Forwarded-For": " 198.51.100.7 , 10.0.0.1"},
			trustProxy: true,
			want:       "198.51.100.7",
		},
		{
			name:       "cloudflare header wins",
			remoteAddr: "192.0.2.10:1234",
			headers: map[string]string{
				"CF-Connecting-IP": "203.0.113.5",
				"X-Forwarded-For":  "198.51.100.7",
			},
			trustProxy: true,
			want:       "203.0.113.5",
		},
		{
			name:       "invalid forwarded header falls back to socket",
			remoteAddr: "192.0.2.10:1234",
			headers:    map[string]string{"X-Forwarded-For": "not-an-ip"},
			trustProxy: true,
			want:       "192.0.2.10",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.RemoteAddr = tt.remoteAddr
			for key, value := range tt.headers {
				req.Header.Set(key, value)
			}
			if got := clientIP(req, tt.trustProxy); got != tt.want {
				t.Fatalf("clientIP() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRetryAfterSeconds(t *testing.T) {
	tests := []struct {
		d    time.Duration
		want int
	}{
		{d: 0, want: 1},
		{d: -time.Second, want: 1},
		{d: time.Nanosecond, want: 1},
		{d: 999 * time.Millisecond, want: 1},
		{d: time.Second, want: 1},
		{d: 1001 * time.Millisecond, want: 2},
		{d: 2500 * time.Millisecond, want: 3},
	}
	for _, tt := range tests {
		if got := retryAfterSeconds(tt.d); got != tt.want {
			t.Fatalf("retryAfterSeconds(%s) = %d, want %d", tt.d, got, tt.want)
		}
	}
}
