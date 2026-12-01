package config

import (
	"testing"

	"github.com/forhumanz/smoll/app/api/internal/ratelimit"
)

func TestLoadFromRateLimitDefaults(t *testing.T) {
	cfg, err := loadFrom(func(string) string { return "" })
	if err != nil {
		t.Fatalf("loadFrom() unexpected error: %v", err)
	}

	want := ratelimit.DefaultConfig()
	if cfg.RateLimit.Read != want.Read {
		t.Errorf("RateLimit.Read = %+v, want %+v", cfg.RateLimit.Read, want.Read)
	}
	if cfg.RateLimit.Write != want.Write {
		t.Errorf("RateLimit.Write = %+v, want %+v", cfg.RateLimit.Write, want.Write)
	}
	if cfg.RateLimit.IdleTTL != want.IdleTTL || cfg.RateLimit.SweepInterval != want.SweepInterval ||
		cfg.RateLimit.MaxKeys != want.MaxKeys {
		t.Errorf("RateLimit internals = %+v, want %+v", cfg.RateLimit, want)
	}
	if cfg.TrustProxyHeaders {
		t.Error("TrustProxyHeaders must default to false")
	}
}

func TestLoadFromRateLimitOverrides(t *testing.T) {
	env := map[string]string{
		"RATE_LIMIT_READ_RPS":    "5.5",
		"RATE_LIMIT_READ_BURST":  "12",
		"RATE_LIMIT_WRITE_RPS":   "1.5",
		"RATE_LIMIT_WRITE_BURST": "3",
		"TRUST_PROXY_HEADERS":    "true",
	}
	cfg, err := loadFrom(func(key string) string { return env[key] })
	if err != nil {
		t.Fatalf("loadFrom() unexpected error: %v", err)
	}

	if cfg.RateLimit.Read.RPS != 5.5 || cfg.RateLimit.Read.Burst != 12 {
		t.Errorf("RateLimit.Read = %+v, want 5.5 rps and burst 12", cfg.RateLimit.Read)
	}
	if cfg.RateLimit.Write.RPS != 1.5 || cfg.RateLimit.Write.Burst != 3 {
		t.Errorf("RateLimit.Write = %+v, want 1.5 rps and burst 3", cfg.RateLimit.Write)
	}
	if !cfg.TrustProxyHeaders {
		t.Error("TrustProxyHeaders = false, want true")
	}
}

func TestLoadFromRateLimitErrors(t *testing.T) {
	tests := []struct {
		name string
		key  string
		raw  string
	}{
		{name: "read rps is not a number", key: "RATE_LIMIT_READ_RPS", raw: "fast"},
		{name: "read rps is zero", key: "RATE_LIMIT_READ_RPS", raw: "0"},
		{name: "read rps is negative", key: "RATE_LIMIT_READ_RPS", raw: "-1"},
		{name: "read rps is NaN", key: "RATE_LIMIT_READ_RPS", raw: "NaN"},
		{name: "read rps is infinite", key: "RATE_LIMIT_READ_RPS", raw: "Inf"},
		{name: "read burst is not an integer", key: "RATE_LIMIT_READ_BURST", raw: "many"},
		{name: "read burst is zero", key: "RATE_LIMIT_READ_BURST", raw: "0"},
		{name: "write rps is zero", key: "RATE_LIMIT_WRITE_RPS", raw: "0"},
		{name: "write burst is negative", key: "RATE_LIMIT_WRITE_BURST", raw: "-5"},
		{name: "trust proxy is not a bool", key: "TRUST_PROXY_HEADERS", raw: "yes"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := loadFrom(func(key string) string {
				if key == tt.key {
					return tt.raw
				}
				return ""
			})
			if err == nil {
				t.Fatalf("loadFrom() error = nil, want an error for %s=%q", tt.key, tt.raw)
			}
		})
	}
}
