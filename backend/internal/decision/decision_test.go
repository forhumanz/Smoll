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
	"github.com/forhumanz/smoll/backend/internal/persona"
	"github.com/forhumanz/smoll/backend/internal/shortlist"
)

// memoryParams is an in-test Store keyed by "userID|contextKey". It has no history.
type memoryParams map[string]map[string]contracts.BetaParams

func (m memoryParams) Params(userID, contextKey string) (map[string]contracts.BetaParams, error) {
	return m[userID+"|"+contextKey], nil
}

func (m memoryParams) History(string) ([]contracts.DecisionSummary, error) {
	return nil, nil
}

// withHistory is an in-test Store with a fixed history, most recent first.
type withHistory struct {
	memoryParams
	decisions []contracts.DecisionSummary
}

func (h withHistory) History(string) ([]contracts.DecisionSummary, error) {
	return h.decisions, nil
}

// presentedIn builds a history entry that presented the given actions.
func presentedIn(ids ...string) contracts.DecisionSummary {
	return contracts.DecisionSummary{Trace: contracts.DecisionTrace{SelectedIDs: ids}}
}

func findPersona(id string) (persona.Persona, bool) {
	p, err := requestPersona(id)
	if err != nil || p == nil {
		return persona.Persona{}, false
	}
	return *p, true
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

func newTestService(completer shortlist.Completer, params Store) *Service {
	return NewService(completer, params, mrand.New(mrand.NewPCG(1, 2)))
}

func officeAfternoon() contracts.Context {
	minutes := 90
	return contracts.Context{
		Location:         "office",
		TimeOfDay:        "afternoon",
		Availability:     "available",
		SedentaryMinutes: &minutes,
		RecentActivity:   "none",
		OutdoorAccess:    contracts.Unknown,
		WithOtherPeople:  contracts.Unknown,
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
	if len(got.Trace.LLMValidatedIDs) != 0 || !slices.Equal(got.Trace.FallbackFilledIDs, got.CandidateActions) {
		t.Fatalf("llm_validated_ids = %v, fallback_filled_ids = %v, want none and all candidates",
			got.Trace.LLMValidatedIDs, got.Trace.FallbackFilledIDs)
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
	if !slices.Equal(got.Trace.LLMValidatedIDs, chosen) || len(got.Trace.FallbackFilledIDs) != 0 {
		t.Fatalf("llm_validated_ids = %v, fallback_filled_ids = %v, want %v and none",
			got.Trace.LLMValidatedIDs, got.Trace.FallbackFilledIDs, chosen)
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
	if got.Trace.LLMUsed || got.Trace.FallbackReason != shortlist.ReasonPartialResponse {
		t.Fatalf("llm_used = %v, fallback_reason = %q, want false and %q: a completed shortlist is not an intact LLM shortlist",
			got.Trace.LLMUsed, got.Trace.FallbackReason, shortlist.ReasonPartialResponse)
	}
	if !slices.Equal(got.Trace.RejectedIDs, []string{"invented_action"}) {
		t.Fatalf("rejected_ids = %v, want [invented_action]", got.Trace.RejectedIDs)
	}
	if !slices.Equal(got.Trace.LLMValidatedIDs, adm[:4]) {
		t.Fatalf("llm_validated_ids = %v, want %v", got.Trace.LLMValidatedIDs, adm[:4])
	}
	if want := []string{adm[4]}; !slices.Equal(got.Trace.FallbackFilledIDs, want) {
		t.Fatalf("fallback_filled_ids = %v, want %v", got.Trace.FallbackFilledIDs, want)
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

func TestPersonaIsDefinedToTheLLMAndDoesNotRestrictItsChoice(t *testing.T) {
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
	answer := []string{avoided, adm[0], adm[1], adm[2], adm[3]}
	completer := &fakeCompleter{answer: llmAnswer(t, answer, "Une phrase.")}
	svc := newTestService(completer, memoryParams{})

	got := decide(t, svc, contracts.DecisionRequest{
		UserID:    "demo-alex",
		PersonaID: "calm",
		Context:   officeAfternoon(),
	})

	if !strings.Contains(completer.user, `"id":"`+avoided+`"`) {
		t.Fatalf("the model was not offered %q, an admissible action", avoided)
	}
	if !strings.Contains(completer.user, calm.Description) {
		t.Fatalf("the model was not given the definition of persona calm: %s", completer.user)
	}
	if !slices.Equal(got.CandidateActions, answer) || !got.Trace.LLMUsed {
		t.Fatalf("candidates = %v llm_used = %v, want the model's own choice %v", got.CandidateActions, got.Trace.LLMUsed, answer)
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

func TestDecideDemotesRecentlyPresentedActionsInTheFallback(t *testing.T) {
	adm := admissibleIDs(t, officeAfternoon())
	store := withHistory{decisions: []contracts.DecisionSummary{presentedIn(adm[0], adm[1])}}
	svc := newTestService(nil, store)

	got := decide(t, svc, contracts.DecisionRequest{UserID: "demo-alex", Context: officeAfternoon()})

	if want := adm[2 : 2+shortlist.Size]; !slices.Equal(got.CandidateActions, want) {
		t.Fatalf("candidates = %v, want the first non-recent actions %v", got.CandidateActions, want)
	}
	if want := []string{adm[0], adm[1]}; !slices.Equal(got.Trace.RecentActionIDs, want) {
		t.Fatalf("recent_action_ids = %v, want %v", got.Trace.RecentActionIDs, want)
	}
}

func TestDecideStillReturnsFiveCandidatesWhenRecentActionsMustBeReused(t *testing.T) {
	adm := admissibleIDs(t, officeAfternoon())
	// Every admissible action was presented lately: they are reused, in order.
	var decisions []contracts.DecisionSummary
	for _, id := range adm {
		decisions = append(decisions, presentedIn(id))
	}
	svc := newTestService(nil, withHistory{decisions: decisions})

	got := decide(t, svc, contracts.DecisionRequest{UserID: "demo-alex", Context: officeAfternoon()})

	if len(got.CandidateActions) != shortlist.Size {
		t.Fatalf("candidates = %v, want %d", got.CandidateActions, shortlist.Size)
	}
	if len(got.PresentedActions) != 2 || got.PresentedActions[0].ID == got.PresentedActions[1].ID {
		t.Fatalf("presented = %+v, want 2 distinct actions", got.PresentedActions)
	}
}

func TestDecideOnlyCountsTheLatestDecisionsAsRecent(t *testing.T) {
	adm := admissibleIDs(t, officeAfternoon())
	store := withHistory{decisions: []contracts.DecisionSummary{
		presentedIn(adm[0]), presentedIn(adm[1]), presentedIn(adm[2]), presentedIn(adm[3]),
	}}
	svc := newTestService(nil, store)

	got := decide(t, svc, contracts.DecisionRequest{UserID: "demo-alex", Context: officeAfternoon()})

	if want := []string{adm[0], adm[1], adm[2]}; !slices.Equal(got.Trace.RecentActionIDs, want) {
		t.Fatalf("recent_action_ids = %v, want the %d latest decisions %v", got.Trace.RecentActionIDs, recentDecisionWindow, want)
	}
}

func TestDecideKeepsTheModelChoiceEvenWhenItRepeatsRecentActions(t *testing.T) {
	adm := admissibleIDs(t, officeAfternoon())
	store := withHistory{decisions: []contracts.DecisionSummary{presentedIn(adm[0])}}
	completer := &fakeCompleter{answer: llmAnswer(t, adm[:shortlist.Size], "Cinq premières actions.")}
	svc := newTestService(completer, store)

	got := decide(t, svc, contracts.DecisionRequest{UserID: "demo-alex", Context: officeAfternoon()})

	if !slices.Equal(got.CandidateActions, adm[:shortlist.Size]) || !got.Trace.LLMUsed {
		t.Fatalf("candidates = %v llm_used = %v, want the model's shortlist unchanged", got.CandidateActions, got.Trace.LLMUsed)
	}
	if !slices.Equal(got.Trace.RecentActionIDs, []string{adm[0]}) {
		t.Fatalf("recent_action_ids = %v, want [%s]", got.Trace.RecentActionIDs, adm[0])
	}
}

func TestDecideSendsPersonaAndRecentActionsToTheLLM(t *testing.T) {
	calm, _ := findPersona("calm")
	adm := admissibleIDs(t, officeAfternoon())
	store := withHistory{decisions: []contracts.DecisionSummary{presentedIn(adm[1])}}
	completer := &fakeCompleter{answer: llmAnswer(t, adm[2:2+shortlist.Size], "Autres actions.")}
	svc := newTestService(completer, store)

	decide(t, svc, contracts.DecisionRequest{UserID: "demo-alex", PersonaID: "calm", Context: officeAfternoon()})

	var sent struct {
		Persona struct {
			ID          string `json:"id"`
			Description string `json:"description"`
		} `json:"persona"`
		Recent []string `json:"recent_action_ids"`
	}
	if err := json.Unmarshal([]byte(completer.user), &sent); err != nil {
		t.Fatalf("user message is not JSON: %v", err)
	}
	if sent.Persona.ID != "calm" || sent.Persona.Description != calm.Description || calm.Description == "" {
		t.Fatalf("persona sent = %+v, want the calm persona %+v", sent.Persona, calm)
	}
	if !slices.Equal(sent.Recent, []string{adm[1]}) {
		t.Fatalf("recent_action_ids sent = %v, want [%s]", sent.Recent, adm[1])
	}
}

func TestDecidePresentsTwoDifferentPrimaryCategoriesWhenPossible(t *testing.T) {
	byID := make(map[string]contracts.Action)
	for _, a := range catalog.All() {
		byID[a.ID] = a
	}
	for seed := uint64(1); seed <= 40; seed++ {
		svc := NewService(nil, memoryParams{}, mrand.New(mrand.NewPCG(seed, 7)))

		got := decide(t, svc, contracts.DecisionRequest{UserID: "demo-alex", Context: officeAfternoon()})

		first := byID[got.PresentedActions[0].ID].Categories[0]
		second := byID[got.PresentedActions[1].ID].Categories[0]
		distinct := map[string]bool{}
		for _, id := range got.CandidateActions {
			distinct[byID[id].Categories[0]] = true
		}
		if len(distinct) > 1 && first == second {
			t.Fatalf("seed %d: presented %v share the primary category %q although %v differ",
				seed, got.PresentedActions, first, distinct)
		}
	}
}

func TestIntensePersonaGetsIntenseActionsWithoutAnyEnergySignal(t *testing.T) {
	intense, _ := findPersona("intense")
	svc := newTestService(nil, memoryParams{})

	got := decide(t, svc, contracts.DecisionRequest{UserID: "demo-alex", PersonaID: "intense", Context: officeAfternoon()})

	byID := make(map[string]contracts.Action)
	for _, a := range catalog.All() {
		byID[a.ID] = a
	}
	for _, id := range got.CandidateActions {
		if !slices.Contains(intense.Preferred, id) || byID[id].Intensity != "medium" && !slices.Contains([]string{"march_on_spot", "dance_short"}, id) {
			t.Fatalf("candidate %q is not one of the persona intense actions: %v", id, got.CandidateActions)
		}
	}
}
