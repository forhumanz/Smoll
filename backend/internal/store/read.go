package store

import (
	"cmp"
	"slices"
	"strings"

	"github.com/forhumanz/smoll/backend/internal/contracts"
)

// History implements Store. Decisions are returned most recent first; equal
// timestamps are ordered by insertion order, the later one first.
func (m *Memory) History(userID string) ([]contracts.DecisionSummary, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	records := make([]*decisionRecord, 0)
	for _, rec := range m.decisions {
		if rec.userID == userID {
			records = append(records, rec)
		}
	}
	slices.SortFunc(records, func(a, b *decisionRecord) int {
		if c := b.createdAt.Compare(a.createdAt); c != 0 {
			return c
		}
		return cmp.Compare(b.seq, a.seq)
	})
	out := make([]contracts.DecisionSummary, 0, len(records))
	for _, rec := range records {
		out = append(out, contracts.DecisionSummary{
			DecisionID: rec.response.DecisionID,
			CreatedAt:  rec.createdAt,
			ContextKey: rec.response.Trace.ContextKey,
			Trace:      rec.response.Trace,
		})
	}
	return out, nil
}

// Stats implements Store. It lists every stored (context_key, action) pair of
// the user, sorted by context_key then action_id.
func (m *Memory) Stats(userID string) ([]contracts.ActionStats, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	out := make([]contracts.ActionStats, 0)
	for key, actions := range m.params {
		if key.userID != userID {
			continue
		}
		for id, p := range actions {
			out = append(out, contracts.ActionStats{
				ContextKey: key.contextKey,
				ActionID:   id,
				Alpha:      p.Alpha,
				Beta:       p.Beta,
			})
		}
	}
	slices.SortFunc(out, func(a, b contracts.ActionStats) int {
		if c := strings.Compare(a.ContextKey, b.ContextKey); c != 0 {
			return c
		}
		return strings.Compare(a.ActionID, b.ActionID)
	})
	return out, nil
}
