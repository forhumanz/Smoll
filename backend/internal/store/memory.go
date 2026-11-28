package store

import (
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/forhumanz/smoll/backend/internal/bandit"
	"github.com/forhumanz/smoll/backend/internal/contracts"
)

// modelKey identifies one set of Beta parameters: (user_id, context_key).
type modelKey struct {
	userID     string
	contextKey string
}

// decisionRecord is one stored decision.
type decisionRecord struct {
	seq       uint64
	userID    string
	createdAt time.Time
	response  contracts.DecisionResponse
}

// Memory is an in-memory Store. Data is lost when the process stops.
type Memory struct {
	mu        sync.Mutex
	nextSeq   uint64
	params    map[modelKey]map[string]contracts.BetaParams
	decisions map[string]*decisionRecord
}

// NewMemory returns an empty Memory store.
func NewMemory() *Memory {
	return &Memory{
		params:    make(map[modelKey]map[string]contracts.BetaParams),
		decisions: make(map[string]*decisionRecord),
	}
}

// Params implements Store. It returns a copy, so callers cannot change the store.
func (m *Memory) Params(userID, contextKey string) (map[string]contracts.BetaParams, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return maps.Clone(m.params[modelKey{userID: userID, contextKey: contextKey}]), nil
}

// SaveDecision implements Store. A decision ID can be saved only once.
func (m *Memory) SaveDecision(userID string, resp contracts.DecisionResponse, createdAt time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.decisions[resp.DecisionID]; exists {
		return fmt.Errorf("decision %q: already stored", resp.DecisionID)
	}
	m.nextSeq++
	m.decisions[resp.DecisionID] = &decisionRecord{
		seq:       m.nextSeq,
		userID:    userID,
		createdAt: createdAt,
		response:  resp,
	}
	return nil
}

// ApplyFeedback implements Store. A decision accepts one feedback event. The
// selected action, when given, must be one of the presented actions. The Beta
// parameters are changed only when the reward rule applies, and the new state
// is written to the trace as beta_after.
func (m *Memory) ApplyFeedback(req contracts.FeedbackRequest, at time.Time) (contracts.FeedbackAck, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	rec, ok := m.decisions[req.DecisionID]
	if !ok {
		return contracts.FeedbackAck{}, fmt.Errorf("decision %q: %w", req.DecisionID, ErrNotFound)
	}
	trace := rec.response.Trace
	if trace.Feedback != nil {
		return contracts.FeedbackAck{}, fmt.Errorf("decision %q: %w", req.DecisionID, ErrFeedbackRecorded)
	}
	if req.SelectedActionID != "" && !slices.Contains(trace.SelectedIDs, req.SelectedActionID) {
		return contracts.FeedbackAck{}, fmt.Errorf("%w: action %q was not presented", ErrInvalidFeedback, req.SelectedActionID)
	}

	key := modelKey{userID: rec.userID, contextKey: trace.ContextKey}
	params := maps.Clone(m.params[key])
	if params == nil {
		params = make(map[string]contracts.BetaParams)
	}
	// bandit.ApplyFeedback changes params only on success, so the stored state
	// stays intact when the feedback is rejected.
	_, changed, err := bandit.ApplyFeedback(params, req)
	if err != nil {
		return contracts.FeedbackAck{}, fmt.Errorf("%w: %v", ErrInvalidFeedback, err)
	}

	event := contracts.FeedbackEvent{
		Response:         req.Response,
		SelectedActionID: req.SelectedActionID,
		RecordedAt:       at,
	}
	trace.Feedback = &event
	if changed {
		m.params[key] = params
		trace.BetaAfter = make(map[string]contracts.BetaParams, len(trace.CandidateIDs))
		for _, id := range trace.CandidateIDs {
			p, ok := params[id]
			if !ok {
				p = bandit.PriorParams()
			}
			trace.BetaAfter[id] = p
		}
	}
	rec.response.Trace = trace

	return contracts.FeedbackAck{DecisionID: req.DecisionID, Feedback: event}, nil
}
