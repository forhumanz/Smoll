package shortlist

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/forhumanz/smoll/app/api/internal/contracts"
	"github.com/forhumanz/smoll/app/api/internal/llm"
	"github.com/forhumanz/smoll/app/api/internal/persona"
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

// Input is everything a shortlist depends on for one decision.
type Input struct {
	// Context is the normalised decision context.
	Context contracts.Context
	// Catalogue is the full action catalogue, used to recognise unknown IDs.
	Catalogue []contracts.Action
	// Admissible are the actions compatible with the context, in catalogue
	// order. The model sees all of them and chooses freely among them.
	Admissible []contracts.Action
	// Persona is the persona of the request. Nil when the request has none.
	// The model gets its description; the deterministic fallback follows its
	// preferred and avoided actions.
	Persona *persona.Persona
	// RecentIDs are the action IDs recently presented to this user, most recent
	// first. The model is told about them. The fallback uses them only when
	// fewer than Size other admissible actions are available.
	RecentIDs []string
}

// Outcome is the shortlist used for the bandit, with the trace data for it.
type Outcome struct {
	// Candidates holds exactly Size distinct admissible action IDs.
	Candidates []string
	// LLMUsed is true only when Candidates are exactly the Size validated IDs
	// returned by the model, with nothing added by the fallback.
	LLMUsed bool
	// FallbackReason is empty when the model's shortlist was used unchanged.
	FallbackReason string
	// Explanation is the model's reason, only when its shortlist was used unchanged.
	Explanation string
	// LLMValidated lists the Candidates that came from the model and passed
	// validation, in the model's order.
	LLMValidated []string
	// FallbackFilled lists the Candidates added by the deterministic fallback.
	FallbackFilled []string
	// Rejected lists the model IDs removed by validation.
	Rejected []Rejection
	// Recent echoes Input.RecentIDs: the recently presented IDs taken into account.
	Recent []string
}

// Complete returns Size distinct IDs in a deterministic order: the valid model
// IDs in the model's order, then the other admissible actions that are not
// recent (in the order given), then the recent ones. Recent actions therefore
// fill the shortlist only when too few others exist. valid must be admissible;
// the caller guarantees it. It returns ErrNotEnoughCandidates when admissible
// cannot supply Size IDs.
func Complete(admissible []contracts.Action, valid, recent []string) ([]string, error) {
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
	for _, recentPass := range []bool{false, true} {
		for _, a := range admissible {
			if slices.Contains(recent, a.ID) == recentPass {
				add(a.ID)
			}
		}
	}
	if len(out) < Size {
		return nil, fmt.Errorf("%w: have %d, need %d", ErrNotEnoughCandidates, len(out), Size)
	}
	return out, nil
}

// fillOrder is the order in which the fallback takes actions: the persona's
// preferred actions first, its avoided actions last. Without a persona it is
// the order given.
func fillOrder(in Input) []contracts.Action {
	if in.Persona == nil {
		return in.Admissible
	}
	shaped := persona.Shape(*in.Persona, in.Admissible)
	for _, a := range in.Admissible {
		if slices.Contains(in.Persona.Avoided, a.ID) {
			shaped = append(shaped, a)
		}
	}
	return shaped
}

// Resolve produces the shortlist for one decision. It asks the model when a
// completer is available, validates the answer, and completes it with the
// deterministic fallback when needed. A nil completer means the LLM is disabled.
// Resolve returns an error only when fewer than Size admissible actions exist.
func Resolve(ctx context.Context, completer Completer, in Input) (Outcome, error) {
	user, err := UserMessage(in)
	if err != nil {
		return Outcome{}, err
	}
	if completer == nil {
		return fallbackOutcome(in, ReasonLLMDisabled)
	}

	raw, err := completer.Complete(ctx, SystemPrompt, user, OutputSchema)
	if err != nil {
		return fallbackOutcome(in, llmErrorReason(err))
	}

	result, err := Validate([]byte(raw), in.Catalogue, in.Admissible)
	if err != nil {
		return fallbackOutcome(in, ReasonInvalidResponse)
	}

	ids, err := Complete(fillOrder(in), result.Valid, in.RecentIDs)
	if err != nil {
		return Outcome{}, err
	}
	out := Outcome{Candidates: ids, LLMValidated: result.Valid, Rejected: result.Rejected, Recent: in.RecentIDs}
	for _, id := range ids {
		if !slices.Contains(result.Valid, id) {
			out.FallbackFilled = append(out.FallbackFilled, id)
		}
	}
	if len(out.FallbackFilled) == 0 {
		out.LLMUsed = true
		out.Explanation = result.Explanation
	} else {
		out.FallbackReason = ReasonPartialResponse
	}
	return out, nil
}

func fallbackOutcome(in Input, reason string) (Outcome, error) {
	ids, err := Complete(fillOrder(in), nil, in.RecentIDs)
	if err != nil {
		return Outcome{}, err
	}
	return Outcome{Candidates: ids, FallbackFilled: ids, FallbackReason: reason, Recent: in.RecentIDs}, nil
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
