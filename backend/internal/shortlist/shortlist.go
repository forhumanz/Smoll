// Package shortlist validates the candidate shortlist returned by the LLM
// (Phase 2, T2.4). The model output is never trusted: every ID is checked
// against the catalogue and against the admissible actions for the current
// context. Invalid IDs are removed and reported; the caller completes the
// shortlist with the deterministic fallback when fewer than Size remain.
package shortlist

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/forhumanz/smoll/backend/internal/contracts"
)

// Size is the number of candidates the LLM must return (runbook section 7).
const Size = 5

// output is the strict JSON shape requested from the LLM (docs/api-contract.md).
type output struct {
	CandidateIDs []string `json:"candidate_ids"`
	Reason       string   `json:"reason"`
}

// Rejection records one candidate removed from the LLM output.
type Rejection struct {
	ActionID string
	Reason   string
}

// Result is the validated shortlist. Valid keeps the LLM order of accepted IDs.
type Result struct {
	Valid       []string
	Rejected    []Rejection
	Explanation string
}

// Validate parses raw LLM output and checks it against the catalogue and the
// admissible actions for the current context. It returns an error when the
// output is not the expected JSON, has the wrong number of IDs, or has an empty
// reason. Individual bad IDs (unknown, duplicated, not admissible) are removed
// and listed in Result.Rejected.
func Validate(raw []byte, catalogue, admissible []contracts.Action) (Result, error) {
	var out output
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&out); err != nil {
		return Result{}, fmt.Errorf("invalid shortlist JSON: %w", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return Result{}, errors.New("invalid shortlist JSON: unexpected data after the object")
	}

	if len(out.CandidateIDs) != Size {
		return Result{}, fmt.Errorf("shortlist must contain %d candidate_ids, got %d", Size, len(out.CandidateIDs))
	}
	if strings.TrimSpace(out.Reason) == "" {
		return Result{}, errors.New("shortlist reason must not be empty")
	}

	inCatalogue := idSet(catalogue)
	isAdmissible := idSet(admissible)
	seen := make(map[string]bool, Size)
	result := Result{Explanation: out.Reason}

	for _, id := range out.CandidateIDs {
		switch {
		case seen[id]:
			result.Rejected = append(result.Rejected, Rejection{ActionID: id, Reason: "duplicate candidate"})
		case !inCatalogue[id]:
			result.Rejected = append(result.Rejected, Rejection{ActionID: id, Reason: "unknown action ID"})
		case !isAdmissible[id]:
			result.Rejected = append(result.Rejected, Rejection{ActionID: id, Reason: "not admissible for this context"})
		default:
			result.Valid = append(result.Valid, id)
		}
		seen[id] = true
	}
	return result, nil
}

func idSet(actions []contracts.Action) map[string]bool {
	ids := make(map[string]bool, len(actions))
	for _, a := range actions {
		ids[a.ID] = true
	}
	return ids
}
