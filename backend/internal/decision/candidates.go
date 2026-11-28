package decision

import (
	"context"
	"fmt"

	"github.com/forhumanz/smoll/backend/internal/contracts"
)

// shortlistSize is the number of candidates the bandit works on (runbook §2, step B).
const shortlistSize = 5

// ShortlistInput is what a CandidateSource receives for one decision.
type ShortlistInput struct {
	Context    contracts.Context
	PersonaID  string             // empty when the request has no persona
	Admissible []contracts.Action // compatible with Context, persona-ordered
}

// Shortlist is the output of a CandidateSource. CandidateIDs must hold
// shortlistSize distinct IDs taken from Admissible. LLMUsed and FallbackReason
// are exposed in the decision trace.
type Shortlist struct {
	CandidateIDs   []string
	Reason         string
	LLMUsed        bool
	FallbackReason string
}

// CandidateSource selects the candidates of a decision. The LLM shortlist
// (Phase 2) implements it; DeterministicSource is the fallback without LLM.
type CandidateSource interface {
	Shortlist(ctx context.Context, in ShortlistInput) (Shortlist, error)
}

// DeterministicSource keeps the first shortlistSize admissible actions. The
// input is already persona-ordered, so this is the deterministic fallback of
// runbook §8 without the recency rule.
type DeterministicSource struct{}

// Shortlist implements CandidateSource.
func (DeterministicSource) Shortlist(_ context.Context, in ShortlistInput) (Shortlist, error) {
	if len(in.Admissible) < shortlistSize {
		return Shortlist{}, fmt.Errorf("need %d admissible actions, got %d", shortlistSize, len(in.Admissible))
	}
	ids := make([]string, 0, shortlistSize)
	for _, a := range in.Admissible[:shortlistSize] {
		ids = append(ids, a.ID)
	}
	return Shortlist{
		CandidateIDs: ids,
		Reason:       "Actions admissibles dans ce contexte.",
	}, nil
}
