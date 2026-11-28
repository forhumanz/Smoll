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
	"slices"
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

// recentDecisionWindow is the number of a user's latest decisions whose
// presented actions count as recently proposed.
const recentDecisionWindow = 3

// Store gives the decision service what it reads from storage. It must be safe
// for concurrent use.
type Store interface {
	// Params returns the stored Beta parameters of one (user, context_key),
	// keyed by action ID. Actions without an entry start at the prior.
	Params(userID, contextKey string) (map[string]contracts.BetaParams, error)
	// History returns the decisions of userID, most recent first.
	History(userID string) ([]contracts.DecisionSummary, error)
}

// Service runs the decision pipeline. It is safe for concurrent use: the random
// source of the sampler is guarded by mu.
type Service struct {
	completer shortlist.Completer
	store     Store

	mu      sync.Mutex
	sampler *bandit.Sampler
}

// NewService returns a Service. completer asks the LLM for the shortlist; nil
// disables the LLM and every decision uses the deterministic fallback. rng
// drives the Thompson draws; a seeded source makes demo decisions reproducible.
func NewService(completer shortlist.Completer, store Store, rng *mrand.Rand) *Service {
	return &Service{
		completer: completer,
		store:     store,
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
	chosenPersona, err := requestPersona(req.PersonaID)
	if err != nil {
		return contracts.DecisionResponse{}, err
	}
	admissible := compatibility.Filter(signals, all).Admissible
	byID := make(map[string]contracts.Action, len(admissible))
	for _, a := range admissible {
		byID[a.ID] = a
	}
	recent, err := s.recentActionIDs(req.UserID)
	if err != nil {
		return contracts.DecisionResponse{}, err
	}

	outcome, err := shortlist.Resolve(ctx, s.completer, shortlist.Input{
		Context:    signals,
		Catalogue:  all,
		Admissible: admissible,
		Persona:    chosenPersona,
		RecentIDs:  recent,
	})
	if err != nil {
		return contracts.DecisionResponse{}, fmt.Errorf("resolve shortlist: %w", err)
	}

	contextKey := contextkey.Key(signals)
	stored, err := s.store.Params(req.UserID, contextKey)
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
		candidates = append(candidates, bandit.Candidate{ActionID: id, Category: primaryCategory(byID[id]), Params: p})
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
			ContextKey:        contextKey,
			LLMUsed:           outcome.LLMUsed,
			FallbackReason:    outcome.FallbackReason,
			CandidateIDs:      outcome.Candidates,
			ValidatedIDs:      outcome.Candidates,
			LLMValidatedIDs:   outcome.LLMValidated,
			FallbackFilledIDs: outcome.FallbackFilled,
			RejectedIDs:       rejectedIDs(outcome.Rejected),
			RecentActionIDs:   outcome.Recent,
			BetaBefore:        betaBefore,
			Samples:           samples,
			SelectedIDs:       selectedIDs,
		},
	}, nil
}

func (s *Service) draw(candidates []bandit.Candidate) ([]bandit.Draw, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sampler.ThompsonDraws(candidates)
}

// recentActionIDs returns the distinct action IDs presented in the user's
// latest decisions, most recent first.
func (s *Service) recentActionIDs(userID string) ([]string, error) {
	history, err := s.store.History(userID)
	if err != nil {
		return nil, fmt.Errorf("load recent decisions: %w", err)
	}
	var recent []string
	for _, d := range history[:min(len(history), recentDecisionWindow)] {
		for _, id := range d.Trace.SelectedIDs {
			if !slices.Contains(recent, id) {
				recent = append(recent, id)
			}
		}
	}
	return recent, nil
}

// requestPersona returns the persona of the request, nil when none was asked
// for, or a *ValidationError for an unknown ID.
func requestPersona(id string) (*persona.Persona, error) {
	if id == "" {
		return nil, nil
	}
	for _, p := range persona.All() {
		if p.ID == id {
			return &p, nil
		}
	}
	return nil, &ValidationError{Field: "persona_id", Message: fmt.Sprintf("unknown persona %q", id)}
}

// primaryCategory is the first category of the action, the one the bandit's
// diversity rule compares. It is empty when the action has none.
func primaryCategory(a contracts.Action) string {
	if len(a.Categories) == 0 {
		return ""
	}
	return a.Categories[0]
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
