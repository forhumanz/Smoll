// Package config loads the runtime configuration of the Go API from the
// environment.
package config

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/forhumanz/smoll/app/api/internal/ratelimit"
)

const (
	defaultPort = 8080
	// The hackathon gateway exposes model aliases (claude-haiku, claude-sonnet,
	// claude-opus); the full Anthropic ID claude-haiku-5-5 is not available there.
	defaultLLMModel   = "claude-haiku"
	defaultLLMTimeout = 10 * time.Second
	// defaultAllowedOrigin is the local frontend dev server (pnpm dev, port 3000).
	defaultAllowedOrigin = "http://localhost:3000"
)

// Config holds the runtime settings of the API.
type Config struct {
	Port int
	// LLMBaseURL is the optional gateway URL. Empty uses the SDK default.
	LLMBaseURL string
	// LLMAPIKey is the runtime credential. Empty disables the LLM, and the
	// deterministic fallback is used instead.
	LLMAPIKey string
	// LLMModel is the Claude model ID used for the shortlist.
	LLMModel string
	// LLMTimeout bounds one shortlist request. The decision falls back when it expires.
	LLMTimeout time.Duration
	// DemoMode enables the demo reset and seed routes. It is off by default.
	DemoMode bool
	// AllowedOrigins are the browser origins allowed to call the API (CORS).
	// They come from CORS_ALLOWED_ORIGINS, a comma-separated list; unset means
	// the local frontend dev server only.
	AllowedOrigins []string
	// RateLimit bounds the requests of each client IP.
	RateLimit ratelimit.Config
	// TrustProxyHeaders reads the client IP from CF-Connecting-IP or
	// X-Forwarded-For. Enable it only behind a trusted proxy.
	TrustProxyHeaders bool
}

// Load reads the configuration from environment variables. An unset PORT falls
// back to 8080; a PORT that is not an integer between 1 and 65535 is an error.
func Load() (Config, error) {
	return loadFrom(os.Getenv)
}

func loadFrom(getenv func(string) string) (Config, error) {
	port := defaultPort
	if raw := getenv("PORT"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			return Config{}, fmt.Errorf("invalid PORT %q: must be an integer: %w", raw, err)
		}
		if parsed < 1 || parsed > 65535 {
			return Config{}, fmt.Errorf("invalid PORT %d: must be between 1 and 65535", parsed)
		}
		port = parsed
	}

	model := getenv("LLM_MODEL")
	if model == "" {
		model = defaultLLMModel
	}

	demoMode := false
	if raw := getenv("DEMO_MODE"); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return Config{}, fmt.Errorf("invalid DEMO_MODE %q: must be true or false: %w", raw, err)
		}
		demoMode = parsed
	}

	origins := []string{defaultAllowedOrigin}
	if raw := getenv("CORS_ALLOWED_ORIGINS"); raw != "" {
		origins = origins[:0]
		for _, o := range strings.Split(raw, ",") {
			if o = strings.TrimSpace(o); o != "" {
				origins = append(origins, o)
			}
		}
	}

	rateLimitCfg := ratelimit.DefaultConfig()
	if err := setPolicy(&rateLimitCfg.Read, getenv, "RATE_LIMIT_READ"); err != nil {
		return Config{}, err
	}
	if err := setPolicy(&rateLimitCfg.Write, getenv, "RATE_LIMIT_WRITE"); err != nil {
		return Config{}, err
	}

	trustProxy := false
	if raw := getenv("TRUST_PROXY_HEADERS"); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return Config{}, fmt.Errorf("invalid TRUST_PROXY_HEADERS %q: must be true or false: %w", raw, err)
		}
		trustProxy = parsed
	}

	return Config{
		Port:              port,
		LLMBaseURL:        getenv("HACKATHON_AI_BASE_URL"),
		LLMAPIKey:         getenv("HACKATHON_AI_KEY"),
		LLMModel:          model,
		LLMTimeout:        defaultLLMTimeout,
		DemoMode:          demoMode,
		AllowedOrigins:    origins,
		RateLimit:         rateLimitCfg,
		TrustProxyHeaders: trustProxy,
	}, nil
}

// setPolicy overrides policy from the <prefix>_RPS and <prefix>_BURST
// environment variables. Unset variables keep the default of policy.
func setPolicy(policy *ratelimit.Policy, getenv func(string) string, prefix string) error {
	if raw := getenv(prefix + "_RPS"); raw != "" {
		parsed, err := strconv.ParseFloat(raw, 64)
		if err != nil || parsed <= 0 || math.IsInf(parsed, 0) || math.IsNaN(parsed) {
			return fmt.Errorf("invalid %s_RPS %q: must be a positive number", prefix, raw)
		}
		policy.RPS = parsed
	}
	if raw := getenv(prefix + "_BURST"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			return fmt.Errorf("invalid %s_BURST %q: must be an integer of at least 1", prefix, raw)
		}
		policy.Burst = parsed
	}
	return nil
}
