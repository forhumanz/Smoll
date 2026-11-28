package httpapi

import (
	"log/slog"
	"net/http"

	"github.com/forhumanz/smoll/backend/internal/contracts"
)

// handleHistory serves GET /api/history?user_id=... Contract: docs/api-contract.md.
func (d Deps) handleHistory(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDQuery(w, r)
	if !ok {
		return
	}
	decisions, err := d.Store.History(userID)
	if err != nil {
		slog.Error("load history", "error", err)
		writeError(w, http.StatusInternalServerError, codeInternal, "internal error", nil)
		return
	}
	writeJSON(w, http.StatusOK, contracts.HistoryResponse{UserID: userID, Decisions: decisions})
}

// handleStats serves GET /api/stats?user_id=... Contract: docs/api-contract.md.
func (d Deps) handleStats(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDQuery(w, r)
	if !ok {
		return
	}
	params, err := d.Store.Stats(userID)
	if err != nil {
		slog.Error("load stats", "error", err)
		writeError(w, http.StatusInternalServerError, codeInternal, "internal error", nil)
		return
	}
	writeJSON(w, http.StatusOK, contracts.StatsResponse{UserID: userID, Params: params})
}

// userIDQuery reads the required user_id query parameter. It writes the 400
// response and returns false when the parameter is missing.
func userIDQuery(w http.ResponseWriter, r *http.Request) (string, bool) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		writeError(w, http.StatusBadRequest, codeInvalidRequest, "user_id is required",
			map[string]string{"field": "user_id"})
		return "", false
	}
	return userID, true
}
