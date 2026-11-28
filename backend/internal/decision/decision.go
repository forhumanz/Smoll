// Package decision runs one decision of the pipeline (runbook §2, steps A to C):
// it normalises the context, filters the catalogue, takes five candidates from
// a CandidateSource, then lets the bandit present two of them. It does not
// persist anything; storage and HTTP come in later Phase 3 tasks.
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
)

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
	candidates CandidateSource
	params     ParamsStore

	mu      sync.Mutex
	sampler *bandit.Sampler
}

// NewService returns a Service. rng drives the Thompson draws; a seeded source
// makes demo decisions reproducible.
func NewService(candidates CandidateSource, params ParamsStore, rng *mrand.Rand) *Service {
	return &Service{
		candidates: candidates,
		params:     params,
		sampler:    bandit.NewSampler(rng),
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
	admissible, err := admissibleActions(signals, req.PersonaID)
	if err != nil {
		return contracts.DecisionResponse{}, err
	}
	byID := make(map[string]contracts.Action, len(admissible))
	for _, a := range admissible {
		byID[a.ID] = a
	}

	shortlist, err := s.candidates.Shortlist(ctx, ShortlistInput{
		Context:    signals,
		PersonaID:  req.PersonaID,
		Admissible: admissible,
	})
	if err != nil {
		return contracts.DecisionResponse{}, fmt.Errorf("select candidates: %w", err)
	}
	if err := checkShortlist(shortlist.CandidateIDs, byID); err != nil {
		return contracts.DecisionResponse{}, fmt.Errorf("invalid shortlist: %w", err)
	}

	contextKey := contextkey.Key(signals)
	stored, err := s.params.Params(req.UserID, contextKey)
	if err != nil {
		return contracts.DecisionResponse{}, fmt.Errorf("load beta parameters: %w", err)
	}
	betaBefore := make(map[string]contracts.BetaParams, len(shortlist.CandidateIDs))
	candidates := make([]bandit.Candidate, 0, len(shortlist.CandidateIDs))
	for _, id := range shortlist.CandidateIDs {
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
		a := byID[d.ActionID]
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
	return contracts.DecisionResponse{
		DecisionID:       decisionID,
		CandidateActions: shortlist.CandidateIDs,
		PresentedActions: presented,
		Reason:           shortlist.Reason,
		Trace: contracts.DecisionTrace{
			ContextKey:     contextKey,
			LLMUsed:        shortlist.LLMUsed,
			FallbackReason: shortlist.FallbackReason,
			CandidateIDs:   shortlist.CandidateIDs,
			ValidatedIDs:   shortlist.CandidateIDs,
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
// persona ordering when a persona is given.
func admissibleActions(signals contracts.Context, personaID string) ([]contracts.Action, error) {
	admissible := compatibility.Filter(signals, catalog.All()).Admissible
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

// checkShortlist verifies what a CandidateSource returned: exactly
// shortlistSize distinct IDs, all admissible for the context.
func checkShortlist(ids []string, admissible map[string]contracts.Action) error {
	if len(ids) != shortlistSize {
		return fmt.Errorf("need %d candidates, got %d", shortlistSize, len(ids))
	}
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if _, ok := admissible[id]; !ok {
			return fmt.Errorf("candidate %q is not admissible", id)
		}
		if seen[id] {
			return fmt.Errorf("duplicate candidate %q", id)
		}
		seen[id] = true
	}
	return nil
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
