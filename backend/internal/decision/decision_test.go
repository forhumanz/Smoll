package decision

import (
	"context"
	"encoding/json"
	"errors"
	mrand "math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/forhumanz/smoll/backend/internal/bandit"
	"github.com/forhumanz/smoll/backend/internal/catalog"
	"github.com/forhumanz/smoll/backend/internal/compatibility"
	"github.com/forhumanz/smoll/backend/internal/contextbuilder"
	"github.com/forhumanz/smoll/backend/internal/contracts"
	"github.com/forhumanz/smoll/backend/internal/shortlist"
)

// memoryParams is an in-test ParamsStore keyed by "userID|contextKey".
type memoryParams map[string]map[string]contracts.BetaParams

func (m memoryParams) Params(userID, contextKey string) (map[string]contracts.BetaParams, error) {
	return m[userID+"|"+contextKey], nil
}

// fakeCompleter is a shortlist.Completer that returns a canned answer and
// records the user message it received.
type fakeCompleter struct {
	answer string
	err    error
	user   string
}

func (f *fakeCompleter) Complete(_ context.Context, _, user string, _ json.RawMessage) (string, error) {
	f.user = user
	return f.answer, f.err
}

// llmAnswer builds the JSON the model is asked to return.
func llmAnswer(t *testing.T, ids []string, reason string) string {
	t.Helper()
	raw, err := json.Marshal(map[string]any{"candidate_ids": ids, "reason": reason})
	if err != nil {
		t.Fatalf("encode llm answer: %v", err)
	}
	return string(raw)
}

func newTestService(completer shortlist.Completer, params ParamsStore) *Service {
	return NewService(completer, params, mrand.New(mrand.NewPCG(1, 2)))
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

func decide(t *testing.T, svc *Service, req contracts.DecisionRequest) contracts.DecisionResponse {
	t.Helper()
	got, err := svc.Decide(context.Background(), req)
	if err != nil {
		t.Fatalf("decide: %v", err)
	}
	return got
}

func TestDecideReturnsTwoDistinctPresentedActionsFromCandidates(t *testing.T) {
	svc := newTestService(nil, memoryParams{})

	got := decide(t, svc, contracts.DecisionRequest{UserID: "demo-alex", Context: officeAfternoon()})

	if len(got.CandidateActions) != shortlist.Size {
		t.Fatalf("candidate actions = %v, want %d", got.CandidateActions, shortlist.Size)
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

func TestDecideWithoutLLMUsesTracedFallback(t *testing.T) {
	svc := newTestService(nil, memoryParams{})

	got := decide(t, svc, contracts.DecisionRequest{UserID: "demo-alex", Context: officeAfternoon()})

	trace := got.Trace
	if trace.ContextKey != "office|afternoon|medium" {
		t.Fatalf("context_key = %q, want office|afternoon|medium", trace.ContextKey)
	}
	if trace.LLMUsed || trace.FallbackReason != shortlist.ReasonLLMDisabled {
		t.Fatalf("llm_used = %v, fallback_reason = %q, want false and %q",
			trace.LLMUsed, trace.FallbackReason, shortlist.ReasonLLMDisabled)
	}
	if want := admissibleIDs(t, officeAfternoon())[:shortlist.Size]; !slices.Equal(got.CandidateActions, want) {
		t.Fatalf("candidates = %v, want the first admissible actions %v", got.CandidateActions, want)
	}
	if got.Reason != defaultReason {
		t.Fatalf("reason = %q, want %q", got.Reason, defaultReason)
	}
}

func TestDecideTraceExposesTheStepsRun(t *testing.T) {
	svc := newTestService(nil, memoryParams{})

	got := decide(t, svc, contracts.DecisionRequest{UserID: "demo-alex", Context: officeAfternoon()})

	trace := got.Trace
	if !slices.Equal(trace.ValidatedIDs, got.CandidateActions) {
		t.Fatalf("validated_ids = %v, want %v", trace.ValidatedIDs, got.CandidateActions)
	}
	if len(trace.BetaBefore) != shortlist.Size || len(trace.Samples) != shortlist.Size {
		t.Fatalf("beta_before has %d entries and samples %d, want %d each",
			len(trace.BetaBefore), len(trace.Samples), shortlist.Size)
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

func TestDecideUsesValidLLMShortlist(t *testing.T) {
	adm := admissibleIDs(t, officeAfternoon())
	// Pick the last five admissible actions so the answer differs from the fallback.
	chosen := adm[len(adm)-shortlist.Size:]
	completer := &fakeCompleter{answer: llmAnswer(t, chosen, "Mouvements courts au bureau.")}
	svc := newTestService(completer, memoryParams{})

	got := decide(t, svc, contracts.DecisionRequest{UserID: "demo-alex", Context: officeAfternoon()})

	if !slices.Equal(got.CandidateActions, chosen) {
		t.Fatalf("candidates = %v, want the LLM shortlist %v", got.CandidateActions, chosen)
	}
	if !got.Trace.LLMUsed || got.Trace.FallbackReason != "" {
		t.Fatalf("llm_used = %v, fallback_reason = %q, want true and empty",
			got.Trace.LLMUsed, got.Trace.FallbackReason)
	}
	if got.Reason != "Mouvements courts au bureau." {
		t.Fatalf("reason = %q, want the model's explanation", got.Reason)
	}
	if got.Trace.RejectedIDs != nil {
		t.Fatalf("rejected_ids = %v, want none", got.Trace.RejectedIDs)
	}
}

func TestDecideCompletesPartialLLMShortlistAndTracesRejections(t *testing.T) {
	adm := admissibleIDs(t, officeAfternoon())
	answer := []string{adm[0], adm[1], adm[2], adm[3], "invented_action"}
	completer := &fakeCompleter{answer: llmAnswer(t, answer, "Une action est inventée.")}
	svc := newTestService(completer, memoryParams{})

	got := decide(t, svc, contracts.DecisionRequest{UserID: "demo-alex", Context: officeAfternoon()})

	if len(got.CandidateActions) != shortlist.Size || slices.Contains(got.CandidateActions, "invented_action") {
		t.Fatalf("candidates = %v, want 5 real actions", got.CandidateActions)
	}
	if !got.Trace.LLMUsed || got.Trace.FallbackReason != shortlist.ReasonPartialResponse {
		t.Fatalf("llm_used = %v, fallback_reason = %q, want true and %q",
			got.Trace.LLMUsed, got.Trace.FallbackReason, shortlist.ReasonPartialResponse)
	}
	if !slices.Equal(got.Trace.RejectedIDs, []string{"invented_action"}) {
		t.Fatalf("rejected_ids = %v, want [invented_action]", got.Trace.RejectedIDs)
	}
}

func TestDecideFallsBackWhenTheLLMFails(t *testing.T) {
	cases := map[string]struct {
		completer *fakeCompleter
		reason    string
	}{
		"invalid JSON": {&fakeCompleter{answer: "pas du JSON"}, shortlist.ReasonInvalidResponse},
		"timeout":      {&fakeCompleter{err: context.DeadlineExceeded}, shortlist.ReasonLLMTimeout},
		"error":        {&fakeCompleter{err: errors.New("gateway down")}, shortlist.ReasonLLMError},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			svc := newTestService(c.completer, memoryParams{})

			got := decide(t, svc, contracts.DecisionRequest{UserID: "demo-alex", Context: officeAfternoon()})

			if got.Trace.LLMUsed || got.Trace.FallbackReason != c.reason {
				t.Fatalf("llm_used = %v, fallback_reason = %q, want false and %q",
					got.Trace.LLMUsed, got.Trace.FallbackReason, c.reason)
			}
			if len(got.PresentedActions) != 2 {
				t.Fatalf("presented = %+v, want 2 despite the LLM failure", got.PresentedActions)
			}
		})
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
	svc := newTestService(nil, store)

	got := decide(t, svc, contracts.DecisionRequest{UserID: "demo-alex", Context: ctx})

	if want := (contracts.BetaParams{Alpha: 7, Beta: 2}); got.Trace.BetaBefore[first] != want {
		t.Fatalf("beta_before[%q] = %+v, want %+v", first, got.Trace.BetaBefore[first], want)
	}
}

func TestDecideAppliesPersonaAvoidance(t *testing.T) {
	calm, ok := findPersona("calm")
	if !ok {
		t.Fatal("persona calm not found")
	}
	svc := newTestService(nil, memoryParams{})

	got := decide(t, svc, contracts.DecisionRequest{
		UserID:    "demo-alex",
		PersonaID: "calm",
		Context:   officeAfternoon(),
	})

	for _, id := range got.CandidateActions {
		if slices.Contains(calm.Avoided, id) {
			t.Fatalf("candidate %q is avoided by persona calm", id)
		}
	}
}

func TestPersonaAvoidedActionsAreHiddenFromTheLLM(t *testing.T) {
	calm, _ := findPersona("calm")
	adm := admissibleIDs(t, officeAfternoon())
	var avoided string
	for _, id := range adm {
		if slices.Contains(calm.Avoided, id) {
			avoided = id
			break
		}
	}
	if avoided == "" {
		t.Skip("no action avoided by calm is admissible in this context")
	}
	// The model tries to propose an action the persona avoids.
	answer := []string{avoided, adm[0], adm[1], adm[2], adm[3]}
	completer := &fakeCompleter{answer: llmAnswer(t, answer, "Inclut une action évitée.")}
	svc := newTestService(completer, memoryParams{})

	got := decide(t, svc, contracts.DecisionRequest{
		UserID:    "demo-alex",
		PersonaID: "calm",
		Context:   officeAfternoon(),
	})

	if strings.Contains(completer.user, `"id":"`+avoided+`"`) {
		t.Fatalf("the model was offered %q, which persona calm avoids", avoided)
	}
	if slices.Contains(got.CandidateActions, avoided) {
		t.Fatalf("candidates %v contain %q, avoided by persona calm", got.CandidateActions, avoided)
	}
	if !slices.Contains(got.Trace.RejectedIDs, avoided) {
		t.Fatalf("rejected_ids = %v, want %q rejected", got.Trace.RejectedIDs, avoided)
	}
}

func TestDecideRejectsMissingUserID(t *testing.T) {
	svc := newTestService(nil, memoryParams{})

	_, err := svc.Decide(context.Background(), contracts.DecisionRequest{Context: officeAfternoon()})
	var verr *ValidationError
	if !errors.As(err, &verr) || verr.Field != "user_id" {
		t.Fatalf("err = %v, want validation error on user_id", err)
	}
}

func TestDecideRejectsUnknownPersona(t *testing.T) {
	svc := newTestService(nil, memoryParams{})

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
	svc := newTestService(nil, memoryParams{})
	ctx := officeAfternoon()
	ctx.Location = "mars"

	_, err := svc.Decide(context.Background(), contracts.DecisionRequest{UserID: "demo-alex", Context: ctx})
	var cerr *contextbuilder.ValidationError
	if !errors.As(err, &cerr) {
		t.Fatalf("err = %v, want a context validation error", err)
	}
}
