// Package httpapi holds the HTTP routing of the Go API. Handlers stay thin:
// business logic lives in the services of later phases.
package httpapi

import (
	"net/http"

	"github.com/forhumanz/smoll/backend/internal/decision"
	"github.com/forhumanz/smoll/backend/internal/store"
)

// Deps are the services the decision routes need.
type Deps struct {
	Decisions *decision.Service
	Store     store.Store
}

// NewRouter returns the HTTP handler exposing every route of the API.
// Phase 1 (T1.1) registered GET /health; Phase 3 adds the decision, feedback,
// history and stats routes.
func NewRouter(deps Deps) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handleHealth)
	mux.HandleFunc("POST /api/decision", deps.handleDecision)
	mux.HandleFunc("POST /api/feedback", deps.handleFeedback)
	mux.HandleFunc("GET /api/history", deps.handleHistory)
	mux.HandleFunc("GET /api/stats", deps.handleStats)
	return mux
}
