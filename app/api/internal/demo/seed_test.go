package demo

import (
	"testing"
	"time"

	"github.com/forhumanz/smoll/app/api/internal/contracts"
	"github.com/forhumanz/smoll/app/api/internal/store"
)

func TestSeedLoadsHistoryNewestFirst(t *testing.T) {
	s := store.NewMemory()
	if err := Seed(s); err != nil {
		t.Fatalf("seed: %v", err)
	}

	got, err := s.History(UserID)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	if len(got) != len(seedData) {
		t.Fatalf("history has %d decisions, want %d", len(got), len(seedData))
	}
	if got[0].DecisionID != "seed-decision-4" {
		t.Fatalf("newest decision = %q, want seed-decision-4", got[0].DecisionID)
	}
	if !got[0].CreatedAt.After(got[1].CreatedAt) {
		t.Fatalf("history is not newest first: %v then %v", got[0].CreatedAt, got[1].CreatedAt)
	}
}

func TestSeedAppliesFeedbackToTheModel(t *testing.T) {
	s := store.NewMemory()
	if err := Seed(s); err != nil {
		t.Fatalf("seed: %v", err)
	}

	params, err := s.Params(UserID, "office|afternoon|medium")
	if err != nil {
		t.Fatalf("params: %v", err)
	}
	if params["walk_window"] != (contracts.BetaParams{Alpha: 2, Beta: 1}) {
		t.Fatalf("walk_window = %+v, want alpha 2", params["walk_window"])
	}
	if params["water_break"] != (contracts.BetaParams{Alpha: 1, Beta: 2}) {
		t.Fatalf("water_break = %+v, want beta 2", params["water_break"])
	}
}

func TestSeedExpiredFeedbackChangesNoParameter(t *testing.T) {
	s := store.NewMemory()
	if err := Seed(s); err != nil {
		t.Fatalf("seed: %v", err)
	}

	params, _ := s.Params(UserID, "other|evening|medium")
	if len(params) != 0 {
		t.Fatalf("parameters = %+v, want none for expired feedback", params)
	}
}

func TestSeedRecordsBetaBeforeFromThePreviousState(t *testing.T) {
	s := store.NewMemory()
	if err := Seed(s); err != nil {
		t.Fatalf("seed: %v", err)
	}

	// The second office decision was made after walk_window had one completed
	// feedback, so its beta_before for walk_window reflects that update.
	history, _ := s.History(UserID)
	var second contracts.DecisionSummary
	for _, d := range history {
		if d.DecisionID == "seed-decision-2" {
			second = d
		}
	}
	if got := second.Trace.BetaBefore["walk_window"]; got != (contracts.BetaParams{Alpha: 2, Beta: 1}) {
		t.Fatalf("beta_before[walk_window] = %+v, want alpha 2", got)
	}
}

func TestSeedIsReproducibleAndReplacesOtherData(t *testing.T) {
	s := store.NewMemory()
	if err := s.SaveDecision("someone-else", contracts.DecisionResponse{DecisionID: "other"}, time.Now()); err != nil {
		t.Fatalf("save other decision: %v", err)
	}

	if err := Seed(s); err != nil {
		t.Fatalf("first seed: %v", err)
	}
	first, _ := s.Stats(UserID)
	if err := Seed(s); err != nil {
		t.Fatalf("second seed: %v", err)
	}
	second, _ := s.Stats(UserID)

	if len(first) == 0 || len(first) != len(second) {
		t.Fatalf("stats differ between seeds: %+v vs %+v", first, second)
	}
	for i := range first {
		if first[i] != second[i] {
			t.Fatalf("stats[%d] differ: %+v vs %+v", i, first[i], second[i])
		}
	}
	other, _ := s.History("someone-else")
	if len(other) != 0 {
		t.Fatalf("seed kept data of another user: %+v", other)
	}
}
