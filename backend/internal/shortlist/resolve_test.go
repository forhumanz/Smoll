package shortlist

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/forhumanz/smoll/backend/internal/contracts"
	"github.com/forhumanz/smoll/backend/internal/llm"
	"github.com/forhumanz/smoll/backend/internal/persona"
)

// fakeCompleter returns a canned answer and records the user message it saw.
type fakeCompleter struct {
	raw      string
	err      error
	gotUser  string
	gotCalls int
}

func (f *fakeCompleter) Complete(_ context.Context, _, user string, _ json.RawMessage) (string, error) {
	f.gotCalls++
	f.gotUser = user
	return f.raw, f.err
}

func ids(actions []contracts.Action) []string {
	out := make([]string, 0, len(actions))
	for _, a := range actions {
		out = append(out, a.ID)
	}
	return out
}

func TestCompleteKeepsValidFirstThenCatalogueOrder(t *testing.T) {
	_, admissible := fixtures()

	got, err := Complete(admissible, []string{"c", "a"}, nil)
	if err != nil {
		t.Fatalf("Complete() unexpected error: %v", err)
	}
	if !slices.Equal(got, []string{"c", "a", "b", "d", "e"}) {
		t.Errorf("Complete() = %v, want [c a b d e]", got)
	}
}

func TestCompleteWithoutValidUsesFirstFiveInOrder(t *testing.T) {
	_, admissible := fixtures()

	got, err := Complete(admissible, nil, nil)
	if err != nil {
		t.Fatalf("Complete() unexpected error: %v", err)
	}
	if !slices.Equal(got, []string{"a", "b", "c", "d", "e"}) {
		t.Errorf("Complete() = %v, want [a b c d e]", got)
	}
}

func TestCompleteErrorsWhenAdmissibleTooSmall(t *testing.T) {
	_, admissible := fixtures()

	if _, err := Complete(admissible[:4], nil, nil); !errors.Is(err, ErrNotEnoughCandidates) {
		t.Errorf("Complete() error = %v, want ErrNotEnoughCandidates", err)
	}
}

func TestResolveUsesValidModelShortlist(t *testing.T) {
	catalogue, admissible := fixtures()
	fake := &fakeCompleter{raw: `{"candidate_ids":["e","d","c","b","a"],"reason":"Calm picks."}`}

	got, err := Resolve(context.Background(), fake, Input{Catalogue: catalogue, Admissible: admissible})
	if err != nil {
		t.Fatalf("Resolve() unexpected error: %v", err)
	}
	if !got.LLMUsed || got.FallbackReason != "" {
		t.Errorf("LLMUsed=%v FallbackReason=%q, want model used without fallback", got.LLMUsed, got.FallbackReason)
	}
	if !slices.Equal(got.Candidates, []string{"e", "d", "c", "b", "a"}) {
		t.Errorf("Candidates = %v, want the model order", got.Candidates)
	}
	if got.Explanation != "Calm picks." {
		t.Errorf("Explanation = %q, want the model reason", got.Explanation)
	}
}

func TestResolveSendsOnlyAdmissibleActions(t *testing.T) {
	catalogue, admissible := fixtures()
	fake := &fakeCompleter{raw: `{"candidate_ids":["a","b","c","d","e"],"reason":"x"}`}

	if _, err := Resolve(context.Background(), fake, Input{Catalogue: catalogue, Admissible: admissible}); err != nil {
		t.Fatalf("Resolve() unexpected error: %v", err)
	}
	if strings.Contains(fake.gotUser, "incompatible") {
		t.Error("the model was sent a non-admissible action")
	}
}

func TestResolveFallsBackWhenLLMDisabled(t *testing.T) {
	catalogue, admissible := fixtures()

	got, err := Resolve(context.Background(), nil, Input{Catalogue: catalogue, Admissible: admissible})
	if err != nil {
		t.Fatalf("Resolve() unexpected error: %v", err)
	}
	if got.LLMUsed || got.FallbackReason != ReasonLLMDisabled {
		t.Errorf("LLMUsed=%v FallbackReason=%q, want fallback with llm_disabled", got.LLMUsed, got.FallbackReason)
	}
	if !slices.Equal(got.Candidates, []string{"a", "b", "c", "d", "e"}) {
		t.Errorf("Candidates = %v, want the deterministic five", got.Candidates)
	}
}

func TestResolveMapsLLMErrorsToReasons(t *testing.T) {
	catalogue, admissible := fixtures()
	tests := []struct {
		name   string
		err    error
		reason string
	}{
		{"refused", llm.ErrRefused, ReasonLLMRefused},
		{"truncated", llm.ErrTruncated, ReasonLLMTruncated},
		{"empty", llm.ErrEmpty, ReasonLLMEmpty},
		{"timeout", context.DeadlineExceeded, ReasonLLMTimeout},
		{"other", fmt.Errorf("gateway down"), ReasonLLMError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeCompleter{err: tt.err}

			got, err := Resolve(context.Background(), fake, Input{Catalogue: catalogue, Admissible: admissible})
			if err != nil {
				t.Fatalf("Resolve() unexpected error: %v", err)
			}
			if got.LLMUsed || got.FallbackReason != tt.reason {
				t.Errorf("FallbackReason = %q, want %q", got.FallbackReason, tt.reason)
			}
			if len(got.Candidates) != Size {
				t.Errorf("candidates = %d, want %d", len(got.Candidates), Size)
			}
		})
	}
}

func TestResolveFallsBackOnInvalidJSON(t *testing.T) {
	catalogue, admissible := fixtures()
	fake := &fakeCompleter{raw: `here is my answer: a, b`}

	got, err := Resolve(context.Background(), fake, Input{Catalogue: catalogue, Admissible: admissible})
	if err != nil {
		t.Fatalf("Resolve() unexpected error: %v", err)
	}
	if got.LLMUsed || got.FallbackReason != ReasonInvalidResponse {
		t.Errorf("FallbackReason = %q, want %q", got.FallbackReason, ReasonInvalidResponse)
	}
}

func TestResolveCompletesPartialModelShortlist(t *testing.T) {
	catalogue, admissible := fixtures()
	// Three valid IDs, two unknown: validation keeps a, b, c and reports two rejections.
	fake := &fakeCompleter{raw: `{"candidate_ids":["a","ghost","b","phantom","c"],"reason":"x"}`}

	got, err := Resolve(context.Background(), fake, Input{Catalogue: catalogue, Admissible: admissible})
	if err != nil {
		t.Fatalf("Resolve() unexpected error: %v", err)
	}
	if got.LLMUsed || got.FallbackReason != ReasonPartialResponse {
		t.Errorf("LLMUsed=%v FallbackReason=%q, want a completed shortlist: not llm_used, partial_llm_shortlist", got.LLMUsed, got.FallbackReason)
	}
	if !slices.Equal(got.LLMValidated, []string{"a", "b", "c"}) || !slices.Equal(got.FallbackFilled, []string{"d", "e"}) {
		t.Errorf("LLMValidated=%v FallbackFilled=%v, want [a b c] and [d e]", got.LLMValidated, got.FallbackFilled)
	}
	if !slices.Equal(got.Candidates, []string{"a", "b", "c", "d", "e"}) {
		t.Errorf("Candidates = %v, want [a b c d e]", got.Candidates)
	}
	if got.Explanation != "" {
		t.Errorf("Explanation = %q, want empty for a completed shortlist", got.Explanation)
	}
	if len(got.Rejected) != 2 {
		t.Errorf("Rejected = %+v, want two", got.Rejected)
	}
}

func TestCompleteKeepsModelIDsAndUsesRecentActionsOnlyAsLastResort(t *testing.T) {
	_, admissible := fixtures()

	got, err := Complete(admissible, []string{"a", "c"}, []string{"a", "b"})
	if err != nil {
		t.Fatalf("Complete() unexpected error: %v", err)
	}
	// The model's IDs stay first (a, c), then non-recent actions (d, e), then recent ones (b).
	if !slices.Equal(got, []string{"a", "c", "d", "e", "b"}) {
		t.Errorf("Complete() = %v, want [a c d e b]", got)
	}
}

func TestCompleteSkipsRecentActionsWhenEnoughOthersExist(t *testing.T) {
	_, admissible := fixtures()
	extra := append(slices.Clone(admissible), contracts.Action{ID: "f"}, contracts.Action{ID: "g"})

	got, err := Complete(extra, nil, []string{"a", "b"})
	if err != nil {
		t.Fatalf("Complete() unexpected error: %v", err)
	}
	if !slices.Equal(got, []string{"c", "d", "e", "f", "g"}) {
		t.Errorf("Complete() = %v, want [c d e f g]", got)
	}
}

func TestResolveFallbackDemotesRecentActionsAndEchoesThem(t *testing.T) {
	catalogue, admissible := fixtures()
	extra := append(slices.Clone(admissible), contracts.Action{ID: "f"}, contracts.Action{ID: "g"})

	got, err := Resolve(context.Background(), nil, Input{Catalogue: catalogue, Admissible: extra, RecentIDs: []string{"a", "b"}})
	if err != nil {
		t.Fatalf("Resolve() unexpected error: %v", err)
	}
	if !slices.Equal(got.Candidates, []string{"c", "d", "e", "f", "g"}) {
		t.Errorf("Candidates = %v, want [c d e f g]", got.Candidates)
	}
	if !slices.Equal(got.Recent, []string{"a", "b"}) {
		t.Errorf("Recent = %v, want [a b]", got.Recent)
	}
	if !slices.Equal(got.FallbackFilled, got.Candidates) || len(got.LLMValidated) != 0 {
		t.Errorf("FallbackFilled=%v LLMValidated=%v, want all fallback and no model IDs", got.FallbackFilled, got.LLMValidated)
	}
}

func TestResolveKeepsAnIntactModelShortlistEvenWhenItIsRecent(t *testing.T) {
	catalogue, admissible := fixtures()
	// Exactly five admissible actions exist, so no non-recent replacement is possible.
	fake := &fakeCompleter{raw: `{"candidate_ids":["a","b","c","d","e"],"reason":"x"}`}

	got, err := Resolve(context.Background(), fake, Input{Catalogue: catalogue, Admissible: admissible, RecentIDs: []string{"a"}})
	if err != nil {
		t.Fatalf("Resolve() unexpected error: %v", err)
	}
	if !got.LLMUsed || got.FallbackReason != "" || len(got.FallbackFilled) != 0 || len(got.Rejected) != 0 {
		t.Errorf("LLMUsed=%v FallbackReason=%q FallbackFilled=%v Rejected=%v, want an intact model shortlist",
			got.LLMUsed, got.FallbackReason, got.FallbackFilled, got.Rejected)
	}
}

func TestResolveErrorsWhenNoFiveAdmissibleActions(t *testing.T) {
	catalogue, admissible := fixtures()

	_, err := Resolve(context.Background(), nil, Input{Catalogue: catalogue, Admissible: admissible[:3]})
	if !errors.Is(err, ErrNotEnoughCandidates) {
		t.Errorf("Resolve() error = %v, want ErrNotEnoughCandidates", err)
	}
}

func TestResolveDoesNotOverrideTheModelBecauseOfRecentActions(t *testing.T) {
	catalogue, admissible := fixtures()
	extra := append(slices.Clone(admissible), contracts.Action{ID: "f"})
	fake := &fakeCompleter{raw: `{"candidate_ids":["a","b","c","d","e"],"reason":"x"}`}

	got, err := Resolve(context.Background(), fake, Input{Catalogue: catalogue, Admissible: extra, RecentIDs: []string{"a"}})
	if err != nil {
		t.Fatalf("Resolve() unexpected error: %v", err)
	}
	if !got.LLMUsed || !slices.Equal(got.Candidates, []string{"a", "b", "c", "d", "e"}) {
		t.Errorf("LLMUsed=%v Candidates=%v, want the model's own shortlist", got.LLMUsed, got.Candidates)
	}
}

func TestResolveSendsAdmissibleActionsInGivenOrderWhateverThePersona(t *testing.T) {
	catalogue, admissible := fixtures()
	p := persona.Persona{ID: "x", Label: "X", Description: "d", Preferred: []string{"e"}, Avoided: []string{"a"}}
	fake := &fakeCompleter{raw: `{"candidate_ids":["a","b","c","d","e"],"reason":"x"}`}

	if _, err := Resolve(context.Background(), fake, Input{Catalogue: catalogue, Admissible: admissible, Persona: &p}); err != nil {
		t.Fatalf("Resolve() unexpected error: %v", err)
	}
	var sent struct {
		Candidates []struct {
			ID string `json:"id"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal([]byte(fake.gotUser), &sent); err != nil {
		t.Fatalf("user message is not JSON: %v", err)
	}
	var order []string
	for _, c := range sent.Candidates {
		order = append(order, c.ID)
	}
	if !slices.Equal(order, []string{"a", "b", "c", "d", "e"}) {
		t.Errorf("candidates sent = %v, want all admissible actions untouched by the persona", order)
	}
}

func TestResolveFallbackFollowsPersonaPreferencesAndKeepsAvoidedActionsLast(t *testing.T) {
	catalogue, admissible := fixtures()
	p := persona.Persona{ID: "x", Label: "X", Description: "d", Preferred: []string{"e"}, Avoided: []string{"a"}}

	got, err := Resolve(context.Background(), nil, Input{Catalogue: catalogue, Admissible: admissible, Persona: &p})
	if err != nil {
		t.Fatalf("Resolve() unexpected error: %v", err)
	}
	// Exactly five admissible actions exist: the avoided one is still needed, but comes last.
	if !slices.Equal(got.Candidates, []string{"e", "b", "c", "d", "a"}) {
		t.Errorf("Candidates = %v, want [e b c d a]", got.Candidates)
	}
}
