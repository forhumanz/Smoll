// Package persona defines the three demo personas (Phase 1). A persona has a
// description, given to the LLM as its definition, and catalogue preferences
// used by the deterministic fallback: avoided actions are removed and preferred
// actions are placed first. Persona labels, IDs and descriptions match the
// frontend demo.
package persona

import (
	"slices"

	"github.com/forhumanz/smoll/app/api/internal/contracts"
)

// Persona holds the catalogue preferences of one demo profile.
type Persona struct {
	ID    string
	Label string
	// Description defines the persona in words, as the frontend shows it.
	Description string
	Preferred   []string
	Avoided     []string
}

// All returns the demo personas. A new slice is built on each call.
func All() []Persona {
	return []Persona{
		{
			ID:          "intense",
			Label:       "Intense",
			Description: "You like short, intense activities. A sharp burst, then you are done.",
			Preferred:   []string{"squats_gentle", "lunges_gentle", "march_on_spot", "dance_short", "jumping_jacks", "high_knees", "wall_pushups", "shadow_boxing"},
			Avoided:     []string{"breathing_pause", "posture_reset", "ankle_circles", "shoulder_rolls", "wrist_stretch", "seated_twist", "slow_walk"},
		},
		{
			ID:          "calm",
			Label:       "Calm",
			Description: "You prefer a calmer activity, and you do not like doing it in front of people.",
			Preferred:   []string{"breathing_pause", "posture_reset", "stretch_seated", "ankle_circles", "mobility_2m", "shoulder_rolls", "wrist_stretch", "seated_twist", "slow_walk"},
			Avoided:     []string{"stand_social", "walk_social", "dance_short", "squats_gentle", "lunges_gentle", "stretch_together", "talk_in_person", "dance_together", "jumping_jacks", "high_knees", "shadow_boxing"},
		},
		{
			ID:          "social",
			Label:       "Social",
			Description: "You prefer activities that can be social, shared with other people.",
			Preferred:   []string{"walk_social", "stand_social", "stretch_together", "talk_in_person", "dance_together", "text_while_standing"},
			Avoided:     []string{"breathing_pause", "dance_short"},
		},
	}
}

// Shape removes the persona's avoided actions from admissible and moves its
// preferred actions to the front. Catalogue order is kept inside each group.
// Shape never adds an action, so admissibility rules still apply.
func Shape(p Persona, admissible []contracts.Action) []contracts.Action {
	preferred := []contracts.Action{}
	others := []contracts.Action{}
	for _, a := range admissible {
		switch {
		case slices.Contains(p.Avoided, a.ID):
			continue
		case slices.Contains(p.Preferred, a.ID):
			preferred = append(preferred, a)
		default:
			others = append(others, a)
		}
	}
	return append(preferred, others...)
}
