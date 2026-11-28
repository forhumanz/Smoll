package decision

import (
	"context"
	"errors"
	mrand "math/rand/v2"
	"slices"
	"testing"

	"github.com/forhumanz/smoll/backend/internal/bandit"
	"github.com/forhumanz/smoll/backend/internal/catalog"
	"github.com/forhumanz/smoll/backend/internal/compatibility"
	"github.com/forhumanz/smoll/backend/internal/contextbuilder"
	"github.com/forhumanz/smoll/backend/internal/contracts"
)

// memoryParams is an in-test ParamsStore keyed by "userID|contextKey".
type memoryParams map[string]map[string]contracts.BetaParams

func (m memoryParams) Params(userID, contextKey string) (map[string]contracts.BetaParams, error) {
	return m[userID+"|"+contextKey], nil
}

// fixedSource returns the same shortlist for every decision.
type fixedSource struct {
	ids []string
}

func (f fixedSource) Shortlist(context.Context, ShortlistInput) (Shortlist, error) {
	return Shortlist{CandidateIDs: f.ids}, nil
}

func newTestService(source CandidateSource, params ParamsStore) *Service {
	return NewService(source, params, mrand.New(mrand.NewPCG(1, 2)))
}

func officeAfternoon() contracts.Context {
	minutes := 90
	return contracts.Context{
		Location:         "office",
		TimeOfDay:        "afternoon",
		Availability:     "available",
		Energy:           "medium",
		SedentaryMinutes: &minutes,
		RecentActivity:   "none",
		OutdoorAccess:    contracts.Unknown,
		WithOtherPeople:  contracts.Unknown,
		CanStand:         "yes",
	}
}

// admissibleIDs returns the catalogue IDs admissible for ctx, in catalogue order.
func admissibleIDs(t *testing.T, ctx contracts.Context) []string {
	t.Helper()
	normalized, err := contextbuilder.Normalize(ctx)
	if err != nil {
		t.Fatalf("normalize context: %v", err)
	}
	var ids []string
	for _, a := range compatibility.Filter(normalized, catalog.All()).Admissible {
		ids = append(ids, a.ID)
	}
	return ids
}

func TestDecideReturnsTwoDistinctPresentedActionsFromCandidates(t *testing.T) {
	svc := newTestService(DeterministicSource{}, memoryParams{})

	got, err := svc.Decide(context.Background(), contracts.DecisionRequest{
		UserID:  "demo-alex",
		Context: officeAfternoon(),
	})
	if err != nil {
		t.Fatalf("decide: %v", err)
	}

	if len(got.CandidateActions) != shortlistSize {
		t.Fatalf("candidate actions = %v, want %d", got.CandidateActions, shortlistSize)
	}
	if len(got.PresentedActions) != 2 {
		t.Fatalf("presented actions = %+v, want 2", got.PresentedActions)
	}
	if got.PresentedActions[0].ID == got.PresentedActions[1].ID {
		t.Fatalf("presented actions repeat %q", got.PresentedActions[0].ID)
	}
	for _, p := range got.PresentedActions {
		if !slices.Contains(got.CandidateActions, p.ID) {
			t.Fatalf("presented %q is not a candidate", p.ID)
		}
		if p.Title == "" || p.Description == "" {
			t.Fatalf("presented %q has an empty title or description", p.ID)
		}
	}
	if len(got.DecisionID) != 36 {
		t.Fatalf("decision_id = %q, want a UUID", got.DecisionID)
	}
}

func TestDecideTraceExposesTheStepsRun(t *testing.T) {
	svc := newTestService(DeterministicSource{}, memoryParams{})

	got, err := svc.Decide(context.Background(), contracts.DecisionRequest{
		UserID:  "demo-alex",
		Context: officeAfternoon(),
	})
	if err != nil {
		t.Fatalf("decide: %v", err)
	}

	trace := got.Trace
	if trace.ContextKey != "office|afternoon|medium" {
		t.Fatalf("context_key = %q, want office|afternoon|medium", trace.ContextKey)
	}
	if trace.LLMUsed {
		t.Fatalf("llm_used = true, want false for the deterministic source")
	}
	if !slices.Equal(trace.ValidatedIDs, got.CandidateActions) {
		t.Fatalf("validated_ids = %v, want %v", trace.ValidatedIDs, got.CandidateActions)
	}
	if len(trace.BetaBefore) != shortlistSize || len(trace.Samples) != shortlistSize {
		t.Fatalf("beta_before has %d entries and samples %d, want %d each",
			len(trace.BetaBefore), len(trace.Samples), shortlistSize)
	}
	for id, p := range trace.BetaBefore {
		if p != bandit.PriorParams() {
			t.Fatalf("beta_before[%q] = %+v, want prior", id, p)
		}
	}
	var presentedIDs []string
	for _, p := range got.PresentedActions {
		presentedIDs = append(presentedIDs, p.ID)
	}
	if !slices.Equal(trace.SelectedIDs, presentedIDs) {
		t.Fatalf("selected_ids = %v, want %v", trace.SelectedIDs, presentedIDs)
	}
}

func TestDecideUsesStoredBetaParams(t *testing.T) {
	ctx := officeAfternoon()
	first := admissibleIDs(t, ctx)[0]
	store := memoryParams{
		"demo-alex|office|afternoon|medium": {
			first: {Alpha: 7, Beta: 2},
		},
	}
	svc := newTestService(DeterministicSource{}, store)

	got, err := svc.Decide(context.Background(), contracts.DecisionRequest{
		UserID:  "demo-alex",
		Context: ctx,
	})
	if err != nil {
		t.Fatalf("decide: %v", err)
	}
	if want := (contracts.BetaParams{Alpha: 7, Beta: 2}); got.Trace.BetaBefore[first] != want {
		t.Fatalf("beta_before[%q] = %+v, want %+v", first, got.Trace.BetaBefore[first], want)
	}
}

func TestDecideAppliesPersonaAvoidance(t *testing.T) {
	calm, ok := findPersona("calm")
	if !ok {
		t.Fatal("persona calm not found")
	}
	svc := newTestService(DeterministicSource{}, memoryParams{})

	got, err := svc.Decide(context.Background(), contracts.DecisionRequest{
		UserID:    "demo-alex",
		PersonaID: "calm",
		Context:   officeAfternoon(),
	})
	if err != nil {
		t.Fatalf("decide: %v", err)
	}
	for _, id := range got.CandidateActions {
		if slices.Contains(calm.Avoided, id) {
			t.Fatalf("candidate %q is avoided by persona calm", id)
		}
	}
}

func TestDecideRejectsMissingUserID(t *testing.T) {
	svc := newTestService(DeterministicSource{}, memoryParams{})

	_, err := svc.Decide(context.Background(), contracts.DecisionRequest{Context: officeAfternoon()})
	var verr *ValidationError
	if !errors.As(err, &verr) || verr.Field != "user_id" {
		t.Fatalf("err = %v, want validation error on user_id", err)
	}
}

func TestDecideRejectsUnknownPersona(t *testing.T) {
	svc := newTestService(DeterministicSource{}, memoryParams{})

	_, err := svc.Decide(context.Background(), contracts.DecisionRequest{
		UserID:    "demo-alex",
		PersonaID: "athlete",
		Context:   officeAfternoon(),
	})
	var verr *ValidationError
	if !errors.As(err, &verr) || verr.Field != "persona_id" {
		t.Fatalf("err = %v, want validation error on persona_id", err)
	}
}

func TestDecideRejectsInvalidContext(t *testing.T) {
	svc := newTestService(DeterministicSource{}, memoryParams{})
	ctx := officeAfternoon()
	ctx.Location = "mars"

	_, err := svc.Decide(context.Background(), contracts.DecisionRequest{UserID: "demo-alex", Context: ctx})
	var cerr *contextbuilder.ValidationError
	if !errors.As(err, &cerr) {
		t.Fatalf("err = %v, want a context validation error", err)
	}
}

func TestDecideRejectsInvalidShortlist(t *testing.T) {
	adm := admissibleIDs(t, officeAfternoon())
	cases := map[string][]string{
		"too few":        adm[:4],
		"duplicate":      {adm[0], adm[0], adm[1], adm[2], adm[3]},
		"not admissible": {"unknown_action", adm[0], adm[1], adm[2], adm[3]},
	}
	for name, ids := range cases {
		t.Run(name, func(t *testing.T) {
			svc := newTestService(fixedSource{ids: ids}, memoryParams{})

			_, err := svc.Decide(context.Background(), contracts.DecisionRequest{
				UserID:  "demo-alex",
				Context: officeAfternoon(),
			})
			if err == nil {
				t.Fatalf("decide with shortlist %v: want error", ids)
			}
		})
	}
}

func TestDeterministicSourceNeedsFiveAdmissibleActions(t *testing.T) {
	adm := []contracts.Action{{ID: "a"}, {ID: "b"}, {ID: "c"}, {ID: "d"}}

	_, err := DeterministicSource{}.Shortlist(context.Background(), ShortlistInput{Admissible: adm})
	if err == nil {
		t.Fatal("shortlist with 4 admissible actions: want error")
	}
}
