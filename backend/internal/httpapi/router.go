// Package httpapi holds the HTTP routing of the Go API. Handlers stay thin:
// business logic lives in the services of later phases.
package httpapi

import (
	"net/http"

	"github.com/forhumanz/smoll/backend/internal/decision"
	"github.com/forhumanz/smoll/backend/internal/store"
)

// Deps are the services the routes need.
type Deps struct {
	Decisions *decision.Service
	Store     store.Store
	// DemoMode registers the demo reset and seed routes. Without it they do not exist.
	DemoMode bool
	// AllowedOrigins are the browser origins allowed to call the API (CORS).
	AllowedOrigins []string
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
	mux.HandleFunc("POST /api/decision", deps.handleDecision)
	mux.HandleFunc("POST /api/feedback", deps.handleFeedback)
	mux.HandleFunc("GET /api/history", deps.handleHistory)
	mux.HandleFunc("GET /api/stats", deps.handleStats)
	if deps.DemoMode {
		mux.HandleFunc("POST /api/demo/reset", deps.handleDemoReset)
		mux.HandleFunc("POST /api/demo/seed", deps.handleDemoSeed)
	}
	return withCORS(mux, deps.AllowedOrigins)
}
