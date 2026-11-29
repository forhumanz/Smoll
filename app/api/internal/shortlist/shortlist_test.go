package shortlist

import (
	"slices"
	"testing"

	"github.com/forhumanz/smoll/app/api/internal/contracts"
)

// catalogue has five actions; admissible excludes "incompatible".
func fixtures() (catalogue, admissible []contracts.Action) {
	catalogue = []contracts.Action{{ID: "a"}, {ID: "b"}, {ID: "c"}, {ID: "d"}, {ID: "e"}, {ID: "incompatible"}}
	admissible = []contracts.Action{{ID: "a"}, {ID: "b"}, {ID: "c"}, {ID: "d"}, {ID: "e"}}
	return catalogue, admissible
}

func TestValidateAcceptsFiveAdmissibleIDs(t *testing.T) {
	catalogue, admissible := fixtures()
	raw := []byte(`{"candidate_ids":["a","b","c","d","e"],"reason":"Short options for this moment."}`)

	got, err := Validate(raw, catalogue, admissible)
	if err != nil {
		t.Fatalf("Validate() unexpected error: %v", err)
	}
	if !slices.Equal(got.Valid, []string{"a", "b", "c", "d", "e"}) {
		t.Errorf("Valid = %v, want all five in order", got.Valid)
	}
	if len(got.Rejected) != 0 {
		t.Errorf("Rejected = %+v, want none", got.Rejected)
	}
	if got.Explanation != "Short options for this moment." {
		t.Errorf("Explanation = %q", got.Explanation)
	}
}

func TestValidateRejectsMalformedJSON(t *testing.T) {
	catalogue, admissible := fixtures()
	tests := map[string]string{
		"not JSON":             `not json`,
		"unknown field":        `{"candidate_ids":["a","b","c","d","e"],"reason":"x","extra":1}`,
		"non-string candidate": `{"candidate_ids":[1,2,3,4,5],"reason":"x"}`,
		"trailing data":        `{"candidate_ids":["a","b","c","d","e"],"reason":"x"} {}`,
	}
	for name, raw := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := Validate([]byte(raw), catalogue, admissible); err == nil {
				t.Error("Validate() error = nil, want error")
			}
		})
	}
}

func TestValidateRejectsWrongCandidateCount(t *testing.T) {
	catalogue, admissible := fixtures()
	tests := map[string]string{
		"four IDs": `{"candidate_ids":["a","b","c","d"],"reason":"x"}`,
		"six IDs":  `{"candidate_ids":["a","b","c","d","e","a"],"reason":"x"}`,
		"no IDs":   `{"candidate_ids":[],"reason":"x"}`,
	}
	for name, raw := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := Validate([]byte(raw), catalogue, admissible); err == nil {
				t.Error("Validate() error = nil, want error")
			}
		})
	}
}

func TestValidateRejectsEmptyReason(t *testing.T) {
	catalogue, admissible := fixtures()
	raw := []byte(`{"candidate_ids":["a","b","c","d","e"],"reason":"   "}`)

	if _, err := Validate(raw, catalogue, admissible); err == nil {
		t.Error("Validate() error = nil, want error for blank reason")
	}
}

func TestValidateRemovesUnknownAndIncompatibleIDs(t *testing.T) {
	catalogue, admissible := fixtures()
	raw := []byte(`{"candidate_ids":["a","ghost","incompatible","b","c"],"reason":"x"}`)

	got, err := Validate(raw, catalogue, admissible)
	if err != nil {
		t.Fatalf("Validate() unexpected error: %v", err)
	}
	if !slices.Equal(got.Valid, []string{"a", "b", "c"}) {
		t.Errorf("Valid = %v, want [a b c]", got.Valid)
	}
	wantReasons := map[string]string{
		"ghost":        "unknown action ID",
		"incompatible": "not admissible for this context",
	}
	if len(got.Rejected) != 2 {
		t.Fatalf("Rejected = %+v, want two", got.Rejected)
	}
	for _, r := range got.Rejected {
		if wantReasons[r.ActionID] != r.Reason {
			t.Errorf("rejection %s = %q, want %q", r.ActionID, r.Reason, wantReasons[r.ActionID])
		}
	}
}

func TestValidateRemovesDuplicates(t *testing.T) {
	catalogue, admissible := fixtures()
	raw := []byte(`{"candidate_ids":["a","a","b","c","d"],"reason":"x"}`)

	got, err := Validate(raw, catalogue, admissible)
	if err != nil {
		t.Fatalf("Validate() unexpected error: %v", err)
	}
	if !slices.Equal(got.Valid, []string{"a", "b", "c", "d"}) {
		t.Errorf("Valid = %v, want [a b c d]", got.Valid)
	}
	if len(got.Rejected) != 1 || got.Rejected[0].ActionID != "a" || got.Rejected[0].Reason != "duplicate candidate" {
		t.Errorf("Rejected = %+v, want one duplicate of a", got.Rejected)
	}
}
