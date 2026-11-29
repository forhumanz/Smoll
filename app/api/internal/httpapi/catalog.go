package httpapi

import (
	"net/http"

	"github.com/forhumanz/smoll/app/api/internal/catalog"
	"github.com/forhumanz/smoll/app/api/internal/contracts"
	"github.com/forhumanz/smoll/app/api/internal/demo"
)

// handleActions serves GET /api/actions: the static action catalogue.
func handleActions(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, contracts.ActionsResponse{Actions: catalog.All()})
}

// handleDemoConfig serves GET /api/demo/config: the demo contexts and personas.
func handleDemoConfig(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, demo.Config())
}
