package shortlist

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/forhumanz/smoll/app/api/internal/contracts"
	"github.com/forhumanz/smoll/app/api/internal/persona"
)

func TestSystemPromptStatesTheContract(t *testing.T) {
	for _, want := range []string{
		"exactement 5 activités",
		"Tu ne crées jamais d'activité",
		"5 IDs doivent être distincts",
		"JSON valide",
		`"candidate_ids"`,
		`"reason"`,
		"recent_action_ids",
		"description",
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
		RecentActivity:  "none",
		OutdoorAccess:   "no",
		WithOtherPeople: "no",
	}

	msg, err := UserMessage(Input{Context: ctx, Admissible: fiveActions()})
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
	if got.Context["location"] != "office" {
		t.Errorf("context not carried through: %v", got.Context)
	}
	if len(got.Candidates) != 5 || got.Candidates[0].ID != "a" || got.Candidates[4].ID != "e" {
		t.Errorf("candidates = %+v, want the five actions in catalogue order", got.Candidates)
	}
}

func TestUserMessageOmitsEquipmentAndNonAdmissibleActions(t *testing.T) {
	msg, err := UserMessage(Input{Admissible: fiveActions()})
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
	_, err := UserMessage(Input{Admissible: fiveActions()[:4]})
	if !errors.Is(err, ErrNotEnoughCandidates) {
		t.Errorf("UserMessage() error = %v, want ErrNotEnoughCandidates", err)
	}
}

func TestUserMessageCarriesUnknownSignalsAsUnknown(t *testing.T) {
	ctx := contracts.Context{
		TimeOfDay:       contracts.Unknown,
		Location:        contracts.Unknown,
		Availability:    contracts.Unknown,
		RecentActivity:  contracts.Unknown,
		OutdoorAccess:   contracts.Unknown,
		WithOtherPeople: contracts.Unknown,
	}
	msg, err := UserMessage(Input{Context: ctx, Admissible: fiveActions()})
	if err != nil {
		t.Fatalf("UserMessage() unexpected error: %v", err)
	}
	if strings.Count(msg, `"unknown"`) < 5 {
		t.Errorf("unknown signals must be sent explicitly, got %s", msg)
	}
}

func TestUserMessageCarriesPersonaAndRecentActions(t *testing.T) {
	p := persona.Persona{ID: "calm", Label: "Calm", Description: "You prefer calm activities.", Preferred: []string{"a"}, Avoided: []string{"z"}}

	msg, err := UserMessage(Input{Admissible: fiveActions(), Persona: &p, RecentIDs: []string{"b", "c"}})
	if err != nil {
		t.Fatalf("UserMessage() unexpected error: %v", err)
	}

	var got struct {
		Persona *struct {
			ID          string `json:"id"`
			Label       string `json:"label"`
			Description string `json:"description"`
		} `json:"persona"`
		Recent []string `json:"recent_action_ids"`
	}
	if err := json.Unmarshal([]byte(msg), &got); err != nil {
		t.Fatalf("UserMessage() is not valid JSON: %v", err)
	}
	if got.Persona == nil || got.Persona.ID != "calm" || got.Persona.Label != "Calm" ||
		got.Persona.Description != "You prefer calm activities." {
		t.Errorf("persona = %+v, want the persona given", got.Persona)
	}
	if strings.Contains(msg, "preferred_action_ids") || strings.Contains(msg, "avoided_action_ids") {
		t.Errorf("the persona must be sent as a description, not as action ID lists: %s", msg)
	}
	if len(got.Recent) != 2 || got.Recent[0] != "b" || got.Recent[1] != "c" {
		t.Errorf("recent_action_ids = %v, want [b c]", got.Recent)
	}
}

func TestUserMessageWithoutPersonaOrRecentActions(t *testing.T) {
	msg, err := UserMessage(Input{Admissible: fiveActions()})
	if err != nil {
		t.Fatalf("UserMessage() unexpected error: %v", err)
	}
	if strings.Contains(msg, `"persona"`) {
		t.Errorf("no persona was given, yet the message has one: %s", msg)
	}
	if !strings.Contains(msg, `"recent_action_ids":[]`) {
		t.Errorf("recent_action_ids must be an empty array, got %s", msg)
	}
}
