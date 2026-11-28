// Package decision runs one decision of the pipeline (runbook §2, steps A to C):
// it normalises the context, filters the catalogue, gets five candidates from
// shortlist.Resolve (LLM with deterministic fallback), then lets the bandit
// present two of them. It does not persist anything: the HTTP layer stores the
// decision.
package decision

import (
	"context"
	crand "crypto/rand"
	"fmt"
	mrand "math/rand/v2"
	"sync"

	"github.com/forhumanz/smoll/backend/internal/bandit"
	"github.com/forhumanz/smoll/backend/internal/catalog"
	"github.com/forhumanz/smoll/backend/internal/compatibility"
	"github.com/forhumanz/smoll/backend/internal/contextbuilder"
	"github.com/forhumanz/smoll/backend/internal/contextkey"
	"github.com/forhumanz/smoll/backend/internal/contracts"
	"github.com/forhumanz/smoll/backend/internal/persona"
	"github.com/forhumanz/smoll/backend/internal/shortlist"
)

// defaultReason explains a decision when the model gave no explanation of its
// own: the LLM was not used, or its shortlist was completed by the fallback.
const defaultReason = "Actions admissibles dans ce contexte."

// ValidationError reports a request field that is missing or unknown.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Message)
}

// ParamsStore gives the stored Beta parameters of one (user, context_key),
// keyed by action ID. Actions without an entry start at the prior. The store
// must be safe for concurrent use.
type ParamsStore interface {
	Params(userID, contextKey string) (map[string]contracts.BetaParams, error)
}

// Service runs the decision pipeline. It is safe for concurrent use: the random
// source of the sampler is guarded by mu.
type Service struct {
	completer shortlist.Completer
	params    ParamsStore

	mu      sync.Mutex
	sampler *bandit.Sampler
}

// NewService returns a Service. completer asks the LLM for the shortlist; nil
// disables the LLM and every decision uses the deterministic fallback. rng
// drives the Thompson draws; a seeded source makes demo decisions reproducible.
func NewService(completer shortlist.Completer, params ParamsStore, rng *mrand.Rand) *Service {
	return &Service{
		completer: completer,
		params:    params,
		sampler:   bandit.NewSampler(rng),
	}
}

// Decide returns the decision for req, with its trace. Invalid input yields a
// *ValidationError or a *contextbuilder.ValidationError.
func (s *Service) Decide(ctx context.Context, req contracts.DecisionRequest) (contracts.DecisionResponse, error) {
	if req.UserID == "" {
		return contracts.DecisionResponse{}, &ValidationError{Field: "user_id", Message: "is required"}
	}
	signals, err := contextbuilder.Normalize(req.Context)
	if err != nil {
		return contracts.DecisionResponse{}, err
	}
	all := catalog.All()
	admissible, err := admissibleActions(signals, req.PersonaID, all)
	if err != nil {
		return contracts.DecisionResponse{}, err
	}
	byID := make(map[string]contracts.Action, len(admissible))
	for _, a := range admissible {
		byID[a.ID] = a
	}

	outcome, err := shortlist.Resolve(ctx, s.completer, signals, all, admissible)
	if err != nil {
		return contracts.DecisionResponse{}, fmt.Errorf("resolve shortlist: %w", err)
	}

	contextKey := contextkey.Key(signals)
	stored, err := s.params.Params(req.UserID, contextKey)
	if err != nil {
		return contracts.DecisionResponse{}, fmt.Errorf("load beta parameters: %w", err)
	}
	betaBefore := make(map[string]contracts.BetaParams, len(outcome.Candidates))
	candidates := make([]bandit.Candidate, 0, len(outcome.Candidates))
	for _, id := range outcome.Candidates {
		p, ok := stored[id]
		if !ok {
			p = bandit.PriorParams()
		}
		betaBefore[id] = p
		candidates = append(candidates, bandit.Candidate{ActionID: id, Params: p})
	}

	draws, err := s.draw(candidates)
	if err != nil {
		return contracts.DecisionResponse{}, fmt.Errorf("draw candidates: %w", err)
	}
	selected, err := bandit.SelectPresented(draws)
	if err != nil {
		return contracts.DecisionResponse{}, fmt.Errorf("select presented actions: %w", err)
	}

	samples := make(map[string]float64, len(draws))
	for _, d := range draws {
		samples[d.ActionID] = d.Theta
	}
	presented := make([]contracts.PresentedAction, 0, len(selected))
	selectedIDs := make([]string, 0, len(selected))
	for _, d := range selected {
		a, ok := byID[d.ActionID]
		if !ok {
			return contracts.DecisionResponse{}, fmt.Errorf("selected action %q is not admissible", d.ActionID)
		}
		presented = append(presented, contracts.PresentedAction{
			ID:          a.ID,
			Title:       a.Title,
			Description: a.Description,
		})
		selectedIDs = append(selectedIDs, a.ID)
	}

	decisionID, err := newUUID()
	if err != nil {
		return contracts.DecisionResponse{}, err
	}
	reason := outcome.Explanation
	if reason == "" {
		reason = defaultReason
	}
	return contracts.DecisionResponse{
		DecisionID:       decisionID,
		CandidateActions: outcome.Candidates,
		PresentedActions: presented,
		Reason:           reason,
		Trace: contracts.DecisionTrace{
			ContextKey:     contextKey,
			LLMUsed:        outcome.LLMUsed,
			FallbackReason: outcome.FallbackReason,
			CandidateIDs:   outcome.Candidates,
			ValidatedIDs:   outcome.Candidates,
			RejectedIDs:    rejectedIDs(outcome.Rejected),
			BetaBefore:     betaBefore,
			Samples:        samples,
			SelectedIDs:    selectedIDs,
		},
	}, nil
}

func (s *Service) draw(candidates []bandit.Candidate) ([]bandit.Draw, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sampler.ThompsonDraws(candidates)
}

// admissibleActions filters the catalogue by compatibility, then applies the
// persona ordering when a persona is given. The persona's avoided actions are
// removed, so neither the model nor the fallback can pick them.
func admissibleActions(signals contracts.Context, personaID string, all []contracts.Action) ([]contracts.Action, error) {
	admissible := compatibility.Filter(signals, all).Admissible
	if personaID == "" {
		return admissible, nil
	}
	p, ok := findPersona(personaID)
	if !ok {
		return nil, &ValidationError{Field: "persona_id", Message: fmt.Sprintf("unknown persona %q", personaID)}
	}
	return persona.Shape(p, admissible), nil
}

func findPersona(id string) (persona.Persona, bool) {
	for _, p := range persona.All() {
		if p.ID == id {
			return p, true
		}
	}
	return persona.Persona{}, false
}

// rejectedIDs lists the action IDs the validator removed from the LLM output.
// It returns nil when nothing was rejected, so rejected_ids is omitted.
func rejectedIDs(rejected []shortlist.Rejection) []string {
	if len(rejected) == 0 {
		return nil
	}
	ids := make([]string, 0, len(rejected))
	for _, r := range rejected {
		ids = append(ids, r.ActionID)
	}
	return ids
}

// newUUID returns a random version 4 UUID for the decision ID.
func newUUID() (string, error) {
	var b [16]byte
	if _, err := crand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate decision id: %w", err)
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}
