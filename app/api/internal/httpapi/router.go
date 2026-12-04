// Package httpapi holds the HTTP routing of the Go API. Handlers stay thin:
// business logic lives in the services of later phases.
package httpapi

import (
	"net/http"

	"github.com/forhumanz/smoll/app/api/internal/decision"
	"github.com/forhumanz/smoll/app/api/internal/ratelimit"
	"github.com/forhumanz/smoll/app/api/internal/store"
	"github.com/forhumanz/smoll/app/api/internal/weather"
)

// Deps are the services the routes need.
type Deps struct {
	Decisions *decision.Service
	Store     store.Store
	// Weather fetches current conditions; nil disables the /api/weather route.
	Weather *weather.Client
	// DemoMode registers the demo reset and seed routes. Without it they do not exist.
	DemoMode bool
	// AllowedOrigins are the browser origins allowed to call the API (CORS).
	AllowedOrigins []string
	// RateLimit, when non-nil, bounds the requests of each client IP. Nil
	// disables rate limiting.
	RateLimit *ratelimit.Limiter
	// TrustProxy makes the rate limiter read the client IP from CF-Connecting-IP
	// or X-Forwarded-For. Enable it only behind a trusted proxy.
	TrustProxy bool
}

// NewRouter returns the HTTP handler exposing every route of the API.
// Phase 1 (T1.1) registered GET /health; Phase 3 adds the decision, feedback,
// history, stats, actions and demo config routes and, in demo mode, reset and
// seed.
func NewRouter(deps Deps) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handleHealth)
	mux.HandleFunc("GET /api/actions", handleActions)
	mux.HandleFunc("GET /api/demo/config", handleDemoConfig)
	if deps.Weather != nil {
		mux.HandleFunc("GET /api/weather", handleWeather(deps.Weather))
	}
	mux.HandleFunc("POST /api/decision", deps.handleDecision)
	mux.HandleFunc("POST /api/feedback", deps.handleFeedback)
	mux.HandleFunc("GET /api/history", deps.handleHistory)
	mux.HandleFunc("GET /api/stats", deps.handleStats)
	if deps.DemoMode {
		mux.HandleFunc("POST /api/demo/reset", deps.handleDemoReset)
		mux.HandleFunc("POST /api/demo/seed", deps.handleDemoSeed)
	}
	// CORS wraps the limiter so preflight requests are answered without a token,
	// and so a 429 still carries the CORS headers the browser needs to read it.
	return withCORS(withRateLimit(mux, deps.RateLimit, deps.TrustProxy), deps.AllowedOrigins)
}
