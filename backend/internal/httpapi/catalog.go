package httpapi

import (
	"net/http"

	"github.com/forhumanz/smoll/backend/internal/catalog"
	"github.com/forhumanz/smoll/backend/internal/contracts"
	"github.com/forhumanz/smoll/backend/internal/demo"
)

// handleActions serves GET /api/actions: the static action catalogue.
// Contract: docs/api-contract.md.
func handleActions(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, contracts.ActionsResponse{Actions: catalog.All()})
}

// handleDemoConfig serves GET /api/demo/config: the demo contexts and personas.
// Contract: docs/api-contract.md.
func handleDemoConfig(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, demo.Config())
}
