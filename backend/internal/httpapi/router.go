// Package httpapi holds the HTTP routing of the Go API. Handlers stay thin:
// business logic lives in the services of later phases.
package httpapi

import "net/http"

// NewRouter returns the HTTP handler exposing every route of the API.
// Phase 1 (T1.1) only registers GET /health.
func NewRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handleHealth)
	return mux
}
