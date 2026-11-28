package shortlist

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/forhumanz/smoll/backend/internal/contracts"
)

func TestSystemPromptStatesTheContract(t *testing.T) {
	for _, want := range []string{
		"exactement 5 activités",
		"Tu ne crées jamais d'activité",
		"5 IDs doivent être distincts",
		"JSON valide",
		`"candidate_ids"`,
		`"reason"`,
	} {
		if !strings.Contains(SystemPrompt, want) {
			t.Errorf("SystemPrompt missing %q", want)
		}
	}
}

func fiveActions() []contracts.Action {
	return []contracts.Action{
		{ID: "a", Title: "A", Description: "da", DurationMinutes: 2, Intensity: "low", Categories: []string{"walking"}, Tags: []string{"short"}, Equipment: []string{}},
		{ID: "b", Title: "B", Description: "db", DurationMinutes: 3, Intensity: "low"},
		{ID: "c", Title: "C", Description: "dc", DurationMinutes: 4, Intensity: "medium"},
		{ID: "d", Title: "D", Description: "dd", DurationMinutes: 5, Intensity: "low"},
		{ID: "e", Title: "E", Description: "de", DurationMinutes: 1, Intensity: "low"},
	}
}

func TestUserMessageIsValidJSONWithContextAndCandidates(t *testing.T) {
	ctx := contracts.Context{
		TimeOfDay:       "afternoon",
		Location:        "office",
		Availability:    "available",
		Energy:          "medium",
		RecentActivity:  "none",
		OutdoorAccess:   "no",
		WithOtherPeople: "no",
		CanStand:        "yes",
	}

	msg, err := UserMessage(ctx, fiveActions())
	if err != nil {
		t.Fatalf("UserMessage() unexpected error: %v", err)
	}

	var got struct {
		Context    map[string]any `json:"context"`
		Candidates []struct {
			ID string `json:"id"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal([]byte(msg), &got); err != nil {
		t.Fatalf("UserMessage() is not valid JSON: %v", err)
	}
	if got.Context["location"] != "office" || got.Context["energy"] != "medium" {
		t.Errorf("context not carried through: %v", got.Context)
	}
	if len(got.Candidates) != 5 || got.Candidates[0].ID != "a" || got.Candidates[4].ID != "e" {
		t.Errorf("candidates = %+v, want the five actions in catalogue order", got.Candidates)
	}
}

func TestUserMessageOmitsEquipmentAndNonAdmissibleActions(t *testing.T) {
	msg, err := UserMessage(contracts.Context{}, fiveActions())
	if err != nil {
		t.Fatalf("UserMessage() unexpected error: %v", err)
	}
	if strings.Contains(msg, "equipment") {
		t.Error("user message must not carry equipment fields")
	}
	if strings.Contains(msg, "incompatible") {
		t.Error("user message contains an action that was not passed as admissible")
	}
}

func TestUserMessageRefusesFewerThanFiveCandidates(t *testing.T) {
	_, err := UserMessage(contracts.Context{}, fiveActions()[:4])
	if !errors.Is(err, ErrNotEnoughCandidates) {
		t.Errorf("UserMessage() error = %v, want ErrNotEnoughCandidates", err)
	}
}

func TestUserMessageCarriesUnknownSignalsAsUnknown(t *testing.T) {
	ctx := contracts.Context{
		TimeOfDay:       contracts.Unknown,
		Location:        contracts.Unknown,
		Availability:    contracts.Unknown,
		Energy:          contracts.Unknown,
		RecentActivity:  contracts.Unknown,
		OutdoorAccess:   contracts.Unknown,
		WithOtherPeople: contracts.Unknown,
		CanStand:        contracts.Unknown,
	}
	msg, err := UserMessage(ctx, fiveActions())
	if err != nil {
		t.Fatalf("UserMessage() unexpected error: %v", err)
	}
	if strings.Count(msg, `"unknown"`) < 5 {
		t.Errorf("unknown signals must be sent explicitly, got %s", msg)
	}
}
