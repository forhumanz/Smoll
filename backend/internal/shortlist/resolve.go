package shortlist

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/forhumanz/smoll/backend/internal/contracts"
	"github.com/forhumanz/smoll/backend/internal/llm"
)

// Reasons recorded in the decision trace when the LLM shortlist is not used
// as-is (api-contract: fallback_reason).
const (
	ReasonLLMDisabled     = "llm_disabled"
	ReasonLLMRefused      = "llm_refused"
	ReasonLLMTruncated    = "llm_truncated"
	ReasonLLMEmpty        = "llm_empty"
	ReasonLLMTimeout      = "llm_timeout"
	ReasonLLMError        = "llm_error"
	ReasonInvalidResponse = "invalid_llm_response"
	ReasonPartialResponse = "partial_llm_shortlist"
)

// Completer sends one system and one user message to the model, with the output
// constrained to schema. *llm.Client implements it; tests use a fake.
type Completer interface {
	Complete(ctx context.Context, system, user string, schema json.RawMessage) (string, error)
}

// Outcome is the shortlist used for the bandit, with the trace data for it.
type Outcome struct {
	// Candidates holds exactly Size distinct admissible action IDs.
	Candidates []string
	// LLMUsed is true when the model returned a response that passed validation.
	LLMUsed bool
	// FallbackReason is empty when the model's shortlist was used unchanged.
	FallbackReason string
	// Explanation is the model's reason, only when its shortlist was used unchanged.
	Explanation string
	// Rejected lists the LLM IDs removed by validation.
	Rejected []Rejection
}

// Complete returns Size distinct IDs: the valid LLM IDs first, in their order,
// then the remaining admissible actions in catalogue order. valid must be
// admissible; the caller guarantees it. It returns ErrNotEnoughCandidates when
// admissible cannot supply Size IDs.
func Complete(admissible []contracts.Action, valid []string) ([]string, error) {
	out := make([]string, 0, Size)
	seen := make(map[string]bool, Size)
	add := func(id string) {
		if len(out) < Size && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	for _, id := range valid {
		add(id)
	}
	for _, a := range admissible {
		add(a.ID)
	}
	if len(out) < Size {
		return nil, fmt.Errorf("%w: have %d, need %d", ErrNotEnoughCandidates, len(out), Size)
	}
	return out, nil
}

// Resolve produces the shortlist for one decision. It asks the model when a
// completer is available, validates the answer, and completes it with the
// deterministic fallback when needed. A nil completer means the LLM is disabled.
// Resolve returns an error only when fewer than Size admissible actions exist.
func Resolve(ctx context.Context, completer Completer, decision contracts.Context, catalogue, admissible []contracts.Action) (Outcome, error) {
	user, err := UserMessage(decision, admissible)
	if err != nil {
		return Outcome{}, err
	}
	if completer == nil {
		return fallbackOutcome(admissible, ReasonLLMDisabled)
	}

	raw, err := completer.Complete(ctx, SystemPrompt, user, OutputSchema)
	if err != nil {
		return fallbackOutcome(admissible, llmErrorReason(err))
	}

	result, err := Validate([]byte(raw), catalogue, admissible)
	if err != nil {
		return fallbackOutcome(admissible, ReasonInvalidResponse)
	}

	ids, err := Complete(admissible, result.Valid)
	if err != nil {
		return Outcome{}, err
	}
	out := Outcome{Candidates: ids, LLMUsed: true, Rejected: result.Rejected}
	if len(result.Valid) == Size {
		out.Explanation = result.Explanation
	} else {
		out.FallbackReason = ReasonPartialResponse
	}
	return out, nil
}

func fallbackOutcome(admissible []contracts.Action, reason string) (Outcome, error) {
	ids, err := Complete(admissible, nil)
	if err != nil {
		return Outcome{}, err
	}
	return Outcome{Candidates: ids, FallbackReason: reason}, nil
}

func llmErrorReason(err error) string {
	switch {
	case errors.Is(err, llm.ErrRefused):
		return ReasonLLMRefused
	case errors.Is(err, llm.ErrTruncated):
		return ReasonLLMTruncated
	case errors.Is(err, llm.ErrEmpty):
		return ReasonLLMEmpty
	case errors.Is(err, context.DeadlineExceeded):
		return ReasonLLMTimeout
	default:
		return ReasonLLMError
	}
}
