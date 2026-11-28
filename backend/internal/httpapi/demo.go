package httpapi

import (
	"log/slog"
	"net/http"

	"github.com/forhumanz/smoll/backend/internal/contracts"
	"github.com/forhumanz/smoll/backend/internal/demo"
)

// handleDemoReset serves POST /api/demo/reset. Only registered in demo mode.
func (d Deps) handleDemoReset(w http.ResponseWriter, _ *http.Request) {
	if err := d.Store.Reset(); err != nil {
		slog.Error("reset demo", "error", err)
		writeError(w, http.StatusInternalServerError, codeInternal, "internal error", nil)
		return
	}
	writeJSON(w, http.StatusOK, contracts.DemoAck{Reset: true})
}

// handleDemoSeed serves POST /api/demo/seed. Only registered in demo mode.
func (d Deps) handleDemoSeed(w http.ResponseWriter, _ *http.Request) {
	if err := demo.Seed(d.Store); err != nil {
		slog.Error("seed demo", "error", err)
		writeError(w, http.StatusInternalServerError, codeInternal, "internal error", nil)
		return
	}
	writeJSON(w, http.StatusOK, contracts.DemoAck{Seeded: true})
}
