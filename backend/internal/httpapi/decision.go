package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/forhumanz/smoll/backend/internal/contextbuilder"
	"github.com/forhumanz/smoll/backend/internal/contracts"
	"github.com/forhumanz/smoll/backend/internal/decision"
	"github.com/forhumanz/smoll/backend/internal/store"
)

// maxBodyBytes caps request bodies; decision and feedback payloads are small.
const maxBodyBytes = 64 << 10

// Error codes of the API contract (docs/api-contract.md).
const (
	codeInvalidRequest = "invalid_request"
	codeNotFound       = "not_found"
	codeInternal       = "internal_error"
)

// handleDecision serves POST /api/decision: it computes the decision and stores it.
// Contract: docs/api-contract.md.
func (d Deps) handleDecision(w http.ResponseWriter, r *http.Request) {
	var req contracts.DecisionRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	resp, err := d.Decisions.Decide(r.Context(), req)
	if err != nil {
		writeDecisionError(w, err)
		return
	}
	if err := d.Store.SaveDecision(req.UserID, resp, time.Now()); err != nil {
		slog.Error("save decision", "error", err)
		writeError(w, http.StatusInternalServerError, codeInternal, "internal error", nil)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// handleFeedback serves POST /api/feedback. Contract: docs/api-contract.md.
func (d Deps) handleFeedback(w http.ResponseWriter, r *http.Request) {
	var req contracts.FeedbackRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.DecisionID == "" {
		writeError(w, http.StatusBadRequest, codeInvalidRequest, "decision_id is required",
			map[string]string{"field": "decision_id"})
		return
	}
	ack, err := d.Store.ApplyFeedback(req, time.Now())
	if err != nil {
		writeFeedbackError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ack)
}

// decodeJSON reads one JSON object from the body into dst. Unknown fields and
// trailing data are rejected. It writes the 400 response and returns false on error.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidRequest, "invalid JSON body", nil)
		return false
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, codeInvalidRequest, "invalid JSON body", nil)
		return false
	}
	return true
}

func writeDecisionError(w http.ResponseWriter, err error) {
	var dv *decision.ValidationError
	var cv *contextbuilder.ValidationError
	switch {
	case errors.As(err, &dv):
		writeError(w, http.StatusBadRequest, codeInvalidRequest, dv.Error(), map[string]string{"field": dv.Field})
	case errors.As(err, &cv):
		writeError(w, http.StatusBadRequest, codeInvalidRequest, cv.Error(), map[string]string{"field": cv.Field})
	default:
		slog.Error("decide", "error", err)
		writeError(w, http.StatusInternalServerError, codeInternal, "internal error", nil)
	}
}

func writeFeedbackError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, codeNotFound, "decision not found", nil)
	case errors.Is(err, store.ErrFeedbackRecorded), errors.Is(err, store.ErrInvalidFeedback):
		writeError(w, http.StatusBadRequest, codeInvalidRequest, err.Error(), nil)
	default:
		slog.Error("apply feedback", "error", err)
		writeError(w, http.StatusInternalServerError, codeInternal, "internal error", nil)
	}
}

func writeError(w http.ResponseWriter, status int, code, message string, details any) {
	writeJSON(w, status, contracts.APIError{Code: code, Message: message, Details: details})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("encode response", "error", err)
	}
}
