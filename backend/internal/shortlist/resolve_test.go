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

	got, err := Complete(admissible, []string{"c", "a"})
	if err != nil {
		t.Fatalf("Complete() unexpected error: %v", err)
	}
	if !slices.Equal(got, []string{"c", "a", "b", "d", "e"}) {
		t.Errorf("Complete() = %v, want [c a b d e]", got)
	}
}

func TestCompleteWithoutValidUsesFirstFiveInOrder(t *testing.T) {
	_, admissible := fixtures()

	got, err := Complete(admissible, nil)
	if err != nil {
		t.Fatalf("Complete() unexpected error: %v", err)
	}
	if !slices.Equal(got, []string{"a", "b", "c", "d", "e"}) {
		t.Errorf("Complete() = %v, want [a b c d e]", got)
	}
}

func TestCompleteErrorsWhenAdmissibleTooSmall(t *testing.T) {
	_, admissible := fixtures()

	if _, err := Complete(admissible[:4], nil); !errors.Is(err, ErrNotEnoughCandidates) {
		t.Errorf("Complete() error = %v, want ErrNotEnoughCandidates", err)
	}
}

func TestResolveUsesValidModelShortlist(t *testing.T) {
	catalogue, admissible := fixtures()
	fake := &fakeCompleter{raw: `{"candidate_ids":["e","d","c","b","a"],"reason":"Calm picks."}`}

	got, err := Resolve(context.Background(), fake, contracts.Context{}, catalogue, admissible)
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

	if _, err := Resolve(context.Background(), fake, contracts.Context{}, catalogue, admissible); err != nil {
		t.Fatalf("Resolve() unexpected error: %v", err)
	}
	if strings.Contains(fake.gotUser, "incompatible") {
		t.Error("the model was sent a non-admissible action")
	}
}

func TestResolveFallsBackWhenLLMDisabled(t *testing.T) {
	catalogue, admissible := fixtures()

	got, err := Resolve(context.Background(), nil, contracts.Context{}, catalogue, admissible)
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

			got, err := Resolve(context.Background(), fake, contracts.Context{}, catalogue, admissible)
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

	got, err := Resolve(context.Background(), fake, contracts.Context{}, catalogue, admissible)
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

	got, err := Resolve(context.Background(), fake, contracts.Context{}, catalogue, admissible)
	if err != nil {
		t.Fatalf("Resolve() unexpected error: %v", err)
	}
	if !got.LLMUsed || got.FallbackReason != ReasonPartialResponse {
		t.Errorf("LLMUsed=%v FallbackReason=%q, want partial model shortlist", got.LLMUsed, got.FallbackReason)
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

func TestResolveErrorsWhenNoFiveAdmissibleActions(t *testing.T) {
	catalogue, admissible := fixtures()

	_, err := Resolve(context.Background(), nil, contracts.Context{}, catalogue, admissible[:3])
	if !errors.Is(err, ErrNotEnoughCandidates) {
		t.Errorf("Resolve() error = %v, want ErrNotEnoughCandidates", err)
	}
}
