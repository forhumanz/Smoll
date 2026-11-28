// Package store persists decisions, their traces and Beta parameters (Phase 3,
// T3.4). The Store interface hides the backend: Memory is the in-memory
// implementation used for the demo, PostgreSQL can replace it later.
package store

import (
	"errors"
	"time"

	"github.com/forhumanz/smoll/backend/internal/contracts"
)

var (
	// ErrNotFound means no decision has the given ID.
	ErrNotFound = errors.New("not found")
	// ErrFeedbackRecorded means the decision already has a feedback event.
	ErrFeedbackRecorded = errors.New("feedback already recorded")
	// ErrInvalidFeedback means the feedback cannot be attributed to the decision.
	ErrInvalidFeedback = errors.New("invalid feedback")
)

// Store persists decisions and Beta parameters. Implementations must be safe
// for concurrent use.
type Store interface {
	// Params returns the Beta parameters of (userID, contextKey), keyed by action
	// ID. The returned map is a copy. Actions without an entry use the prior.
	Params(userID, contextKey string) (map[string]contracts.BetaParams, error)

	// Reset removes every decision and every Beta parameter. Used by the demo.
	Reset() error

	// History returns the decisions of userID, most recent first.
	History(userID string) ([]contracts.DecisionSummary, error)

	// Stats returns the Beta parameters of every (context_key, action) of userID,
	// sorted by context_key then action_id.
	Stats(userID string) ([]contracts.ActionStats, error)

	// SaveDecision stores the response and its trace under resp.DecisionID.
	SaveDecision(userID string, resp contracts.DecisionResponse, createdAt time.Time) error

	// ApplyFeedback records one feedback event on a decision and applies the
	// reward rule to the Beta parameters. The feedback is always stored in the
	// trace, even when no parameter changes.
	ApplyFeedback(req contracts.FeedbackRequest, at time.Time) (contracts.FeedbackAck, error)
}
