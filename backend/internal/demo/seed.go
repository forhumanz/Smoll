// Package demo holds the fixed demo data of the API (Phase 3, T3.7). The seed is
// deterministic: loading it twice gives the same state, so a rehearsal always
// starts from the same history.
package demo

import (
	"fmt"
	"time"

	"github.com/forhumanz/smoll/backend/internal/bandit"
	"github.com/forhumanz/smoll/backend/internal/catalog"
	"github.com/forhumanz/smoll/backend/internal/contracts"
	"github.com/forhumanz/smoll/backend/internal/store"
)

// UserID is the demo persona whose history the seed loads.
const UserID = "demo-alex"

// seedDecision is one decision of the seed. feedback is nil when the user did
// not answer.
type seedDecision struct {
	id         string
	createdAt  time.Time
	contextKey string
	candidates []string
	selected   []string
	feedback   *seedFeedback
}

type seedFeedback struct {
	at       time.Time
	response contracts.ResponseType
	actionID string
}

var cet = time.FixedZone("CET", 3600)

// seedData follows the three demo contexts of the frontend: office, home and
// family. Action IDs come from the catalogue.
var seedData = []seedDecision{
	{
		id:         "seed-decision-1",
		createdAt:  time.Date(2026, time.November, 23, 14, 30, 0, 0, cet),
		contextKey: "office|afternoon|medium",
		candidates: []string{"walk_short", "walk_window", "hallway_walk", "water_break", "coffee_walk"},
		selected:   []string{"walk_window", "coffee_walk"},
		feedback: &seedFeedback{
			at:       time.Date(2026, time.November, 23, 14, 32, 0, 0, cet),
			response: contracts.ResponseCompleted,
			actionID: "walk_window",
		},
	},
	{
		id:         "seed-decision-2",
		createdAt:  time.Date(2026, time.November, 23, 15, 45, 0, 0, cet),
		contextKey: "office|afternoon|medium",
		candidates: []string{"walk_short", "walk_window", "hallway_walk", "water_break", "coffee_walk"},
		selected:   []string{"walk_short", "water_break"},
		feedback: &seedFeedback{
			at:       time.Date(2026, time.November, 23, 15, 47, 0, 0, cet),
			response: contracts.ResponseDeclined,
			actionID: "water_break",
		},
	},
	{
		id:         "seed-decision-3",
		createdAt:  time.Date(2026, time.November, 27, 20, 15, 0, 0, cet),
		contextKey: "other|evening|medium",
		candidates: []string{"mobility_2m", "posture_reset", "stretch_seated", "breathing_pause", "sit_to_stand"},
		selected:   []string{"mobility_2m", "stretch_seated"},
		feedback: &seedFeedback{
			at:       time.Date(2026, time.November, 27, 20, 20, 0, 0, cet),
			response: contracts.ResponseExpired,
		},
	},
	{
		id:         "seed-decision-4",
		createdAt:  time.Date(2026, time.November, 28, 17, 0, 0, 0, cet),
		contextKey: "home|afternoon|medium",
		candidates: []string{"walk_short", "hallway_walk", "water_break", "mobility_2m", "sit_to_stand"},
		selected:   []string{"walk_short", "sit_to_stand"},
	},
}

// Seed resets the store and loads the demo history of UserID. Each decision
// stores beta_before from the parameters known at its creation, and each
// feedback goes through the store's reward rule.
func Seed(s store.Store) error {
	if err := s.Reset(); err != nil {
		return fmt.Errorf("reset before seed: %w", err)
	}
	titles := make(map[string]contracts.Action)
	for _, a := range catalog.All() {
		titles[a.ID] = a
	}

	for _, d := range seedData {
		params, err := s.Params(UserID, d.contextKey)
		if err != nil {
			return fmt.Errorf("seed %s: read parameters: %w", d.id, err)
		}
		before := make(map[string]contracts.BetaParams, len(d.candidates))
		for _, id := range d.candidates {
			p, ok := params[id]
			if !ok {
				p = bandit.PriorParams()
			}
			before[id] = p
		}

		presented := make([]contracts.PresentedAction, 0, len(d.selected))
		for _, id := range d.selected {
			a, ok := titles[id]
			if !ok {
				return fmt.Errorf("seed %s: action %q is not in the catalogue", d.id, id)
			}
			presented = append(presented, contracts.PresentedAction{ID: a.ID, Title: a.Title, Description: a.Description})
		}

		resp := contracts.DecisionResponse{
			DecisionID:       d.id,
			CandidateActions: d.candidates,
			PresentedActions: presented,
			Reason:           "Demo data.",
			Trace: contracts.DecisionTrace{
				ContextKey:   d.contextKey,
				LLMUsed:      false,
				CandidateIDs: d.candidates,
				ValidatedIDs: d.candidates,
				BetaBefore:   before,
				SelectedIDs:  d.selected,
			},
		}
		if err := s.SaveDecision(UserID, resp, d.createdAt); err != nil {
			return fmt.Errorf("seed %s: save decision: %w", d.id, err)
		}
		if d.feedback != nil {
			if _, err := s.ApplyFeedback(contracts.FeedbackRequest{
				DecisionID:       d.id,
				Response:         d.feedback.response,
				SelectedActionID: d.feedback.actionID,
			}, d.feedback.at); err != nil {
				return fmt.Errorf("seed %s: apply feedback: %w", d.id, err)
			}
		}
	}
	return nil
}
