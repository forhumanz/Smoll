package contracts

import (
	"encoding/json"
	"testing"
	"time"
)

func TestDecisionResponseJSONRoundTrip(t *testing.T) {
	want := DecisionResponse{
		DecisionID:       "decision-1",
		CandidateActions: []string{"walk_short", "mobility_2m", "water_break", "stairs_easy", "stretch_upper"},
		PresentedActions: []PresentedAction{
			{ID: "walk_short", Title: "Petite marche", Description: "Marche quelques minutes."},
			{ID: "mobility_2m", Title: "Mobilité 2 min", Description: "Quelques mouvements doux."},
		},
		Reason: "Actions courtes et accessibles dans ce contexte.",
		Trace: DecisionTrace{
			ContextKey:   "office|afternoon|long",
			LLMUsed:      true,
			CandidateIDs: []string{"walk_short", "mobility_2m"},
			ValidatedIDs: []string{"walk_short", "mobility_2m"},
			BetaBefore: map[string]BetaParams{
				"walk_short": {Alpha: 1, Beta: 1},
			},
			SelectedIDs: []string{"walk_short", "mobility_2m"},
		},
	}

	data, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("marshal decision response: %v", err)
	}

	var got DecisionResponse
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal decision response: %v", err)
	}

	if got.DecisionID != want.DecisionID {
		t.Fatalf("decision_id = %q, want %q", got.DecisionID, want.DecisionID)
	}
	if len(got.PresentedActions) != 2 || got.PresentedActions[0].ID != "walk_short" {
		t.Fatalf("presented actions = %+v, want walk_short first", got.PresentedActions)
	}
	if !got.Trace.LLMUsed || got.Trace.BetaBefore["walk_short"].Alpha != 1 {
		t.Fatalf("trace = %+v, want llm_used and alpha=1", got.Trace)
	}
}

func TestDecisionRequestPersonaIDIsOptional(t *testing.T) {
	withoutPersona, err := json.Marshal(DecisionRequest{UserID: "demo-alex"})
	if err != nil {
		t.Fatalf("marshal decision request: %v", err)
	}
	var absent map[string]any
	if err := json.Unmarshal(withoutPersona, &absent); err != nil {
		t.Fatalf("unmarshal decision request: %v", err)
	}
	if _, ok := absent["persona_id"]; ok {
		t.Fatalf("persona_id present without persona: %s", withoutPersona)
	}

	withPersona, err := json.Marshal(DecisionRequest{UserID: "demo-alex", PersonaID: "calm"})
	if err != nil {
		t.Fatalf("marshal decision request with persona: %v", err)
	}
	var got DecisionRequest
	if err := json.Unmarshal(withPersona, &got); err != nil {
		t.Fatalf("unmarshal decision request with persona: %v", err)
	}
	if got.PersonaID != "calm" {
		t.Fatalf("persona_id = %q, want calm", got.PersonaID)
	}
}

func TestFeedbackRequestKeepsResponseKindsDistinct(t *testing.T) {
	for _, kind := range []ResponseType{
		ResponseCompleted,
		ResponseSelected,
		ResponseDeclined,
		ResponseExpired,
	} {
		data, err := json.Marshal(FeedbackRequest{
			DecisionID:       "decision-1",
			Response:         kind,
			SelectedActionID: "walk_short",
		})
		if err != nil {
			t.Fatalf("marshal %q: %v", kind, err)
		}

		var got FeedbackRequest
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatalf("unmarshal %q: %v", kind, err)
		}
		if got.Response != kind {
			t.Fatalf("response = %q, want %q", got.Response, kind)
		}
	}
}

func TestFeedbackEventTimestampUsesISO8601(t *testing.T) {
	when := time.Date(2026, time.November, 28, 14, 30, 0, 0, time.FixedZone("CET", 3600))
	data, err := json.Marshal(FeedbackEvent{
		Response:   ResponseCompleted,
		RecordedAt: when,
	})
	if err != nil {
		t.Fatalf("marshal feedback event: %v", err)
	}

	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal feedback event: %v", err)
	}
	if got["recorded_at"] != "2026-11-28T14:30:00+01:00" {
		t.Fatalf("recorded_at = %v, want ISO-8601 value", got["recorded_at"])
	}
}
