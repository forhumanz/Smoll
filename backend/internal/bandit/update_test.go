package bandit

import (
	"testing"

	"github.com/forhumanz/smoll/backend/internal/contracts"
)

func baseParams() map[string]contracts.BetaParams {
	return map[string]contracts.BetaParams{
		"walk_short":  {Alpha: 1, Beta: 1},
		"water_break": {Alpha: 3, Beta: 2},
	}
}

func TestApplyFeedbackCompletedIncrementsAlphaOnly(t *testing.T) {
	params := baseParams()

	update, changed, err := ApplyFeedback(params, contracts.FeedbackRequest{
		DecisionID:       "d1",
		Response:         contracts.ResponseCompleted,
		SelectedActionID: "walk_short",
	})
	if err != nil {
		t.Fatalf("ApplyFeedback() unexpected error: %v", err)
	}
	if !changed || update.ActionID != "walk_short" {
		t.Fatalf("update = %+v changed=%v, want walk_short changed", update, changed)
	}
	want := contracts.BetaParams{Alpha: 2, Beta: 1}
	if params["walk_short"] != want || update.Params != want {
		t.Errorf("walk_short params = %+v, update = %+v, want %+v", params["walk_short"], update.Params, want)
	}
	if params["water_break"] != (contracts.BetaParams{Alpha: 3, Beta: 2}) {
		t.Errorf("other action changed: %+v", params["water_break"])
	}
}

func TestApplyFeedbackDeclinedIncrementsBetaOnlyForThatAction(t *testing.T) {
	params := baseParams()

	update, changed, err := ApplyFeedback(params, contracts.FeedbackRequest{
		DecisionID:       "d1",
		Response:         contracts.ResponseDeclined,
		SelectedActionID: "water_break",
	})
	if err != nil {
		t.Fatalf("ApplyFeedback() unexpected error: %v", err)
	}
	if !changed || update.ActionID != "water_break" {
		t.Fatalf("update = %+v changed=%v, want water_break changed", update, changed)
	}
	if params["water_break"] != (contracts.BetaParams{Alpha: 3, Beta: 3}) {
		t.Errorf("water_break = %+v, want alpha 3 beta 3", params["water_break"])
	}
	if params["walk_short"] != (contracts.BetaParams{Alpha: 1, Beta: 1}) {
		t.Errorf("other option penalised: %+v", params["walk_short"])
	}
}

func TestApplyFeedbackWithoutUpdateLeavesParamsUnchanged(t *testing.T) {
	tests := []struct {
		name string
		fb   contracts.FeedbackRequest
	}{
		{"selected is not completed", contracts.FeedbackRequest{Response: contracts.ResponseSelected, SelectedActionID: "walk_short"}},
		{"expired", contracts.FeedbackRequest{Response: contracts.ResponseExpired}},
		{"expired with an action", contracts.FeedbackRequest{Response: contracts.ResponseExpired, SelectedActionID: "walk_short"}},
		{"declined without action", contracts.FeedbackRequest{Response: contracts.ResponseDeclined}},
		{"completed without action", contracts.FeedbackRequest{Response: contracts.ResponseCompleted}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := baseParams()

			_, changed, err := ApplyFeedback(params, tt.fb)
			if err != nil {
				t.Fatalf("ApplyFeedback() unexpected error: %v", err)
			}
			if changed {
				t.Error("changed = true, want no update")
			}
			if len(params) != 2 || params["walk_short"] != (contracts.BetaParams{Alpha: 1, Beta: 1}) ||
				params["water_break"] != (contracts.BetaParams{Alpha: 3, Beta: 2}) {
				t.Errorf("params changed: %+v", params)
			}
		})
	}
}

func TestApplyFeedbackInitialisesMissingActionFromPrior(t *testing.T) {
	params := map[string]contracts.BetaParams{}

	if _, _, err := ApplyFeedback(params, contracts.FeedbackRequest{
		Response:         contracts.ResponseCompleted,
		SelectedActionID: "stretch_upper",
	}); err != nil {
		t.Fatalf("ApplyFeedback() unexpected error: %v", err)
	}
	if params["stretch_upper"] != (contracts.BetaParams{Alpha: 2, Beta: 1}) {
		t.Errorf("stretch_upper = %+v, want prior 1/1 then alpha 2", params["stretch_upper"])
	}
}

func TestApplyFeedbackAccumulatesAcrossEvents(t *testing.T) {
	params := map[string]contracts.BetaParams{}
	events := []contracts.ResponseType{
		contracts.ResponseCompleted,
		contracts.ResponseCompleted,
		contracts.ResponseDeclined,
	}
	for _, r := range events {
		if _, _, err := ApplyFeedback(params, contracts.FeedbackRequest{
			Response:         r,
			SelectedActionID: "walk_short",
		}); err != nil {
			t.Fatalf("ApplyFeedback(%s) unexpected error: %v", r, err)
		}
	}
	if params["walk_short"] != (contracts.BetaParams{Alpha: 3, Beta: 2}) {
		t.Errorf("walk_short = %+v, want alpha 3 beta 2", params["walk_short"])
	}
}

func TestApplyFeedbackRejectsUnknownResponse(t *testing.T) {
	params := baseParams()

	_, changed, err := ApplyFeedback(params, contracts.FeedbackRequest{
		Response:         contracts.ResponseType("maybe"),
		SelectedActionID: "walk_short",
	})
	if err == nil {
		t.Fatal("ApplyFeedback() error = nil, want error for unknown response")
	}
	if changed || params["walk_short"] != (contracts.BetaParams{Alpha: 1, Beta: 1}) {
		t.Errorf("unknown response changed params: %+v", params)
	}
}
