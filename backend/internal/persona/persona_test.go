package persona

import (
	"slices"
	"testing"

	"github.com/forhumanz/smoll/backend/internal/catalog"
	"github.com/forhumanz/smoll/backend/internal/compatibility"
	"github.com/forhumanz/smoll/backend/internal/contracts"
)

func actionIDs(actions []contracts.Action) []string {
	ids := make([]string, 0, len(actions))
	for _, a := range actions {
		ids = append(ids, a.ID)
	}
	return ids
}

// declaredContext declares every signal a persona may depend on.
func declaredContext() contracts.Context {
	return contracts.Context{
		TimeOfDay:       contracts.Unknown,
		Location:        contracts.Unknown,
		Availability:    contracts.Unknown,
		Energy:          "high",
		RecentActivity:  contracts.Unknown,
		OutdoorAccess:   "yes",
		WithOtherPeople: "yes",
		CanStand:        "yes",
	}
}

func TestDemoPersonasMatchFrontend(t *testing.T) {
	want := []struct{ id, label string }{
		{"intense", "Intense"},
		{"calm", "Calm"},
		{"social", "Social"},
	}
	got := All()
	if len(got) != len(want) {
		t.Fatalf("persona count = %d, want %d", len(got), len(want))
	}
	for i, w := range want {
		if got[i].ID != w.id || got[i].Label != w.label {
			t.Errorf("persona %d = %s/%s, want %s/%s", i, got[i].ID, got[i].Label, w.id, w.label)
		}
	}
}

func TestPersonaPreferencesReferenceCatalogue(t *testing.T) {
	known := map[string]bool{}
	for _, a := range catalog.All() {
		known[a.ID] = true
	}
	for _, p := range All() {
		for _, id := range append(slices.Clone(p.Preferred), p.Avoided...) {
			if !known[id] {
				t.Errorf("%s: unknown action ID %q", p.ID, id)
			}
		}
		for _, id := range p.Preferred {
			if slices.Contains(p.Avoided, id) {
				t.Errorf("%s: %q is both preferred and avoided", p.ID, id)
			}
		}
	}
}

func TestShapeRemovesAvoidedAndPutsPreferredFirst(t *testing.T) {
	p := Persona{ID: "p", Preferred: []string{"c"}, Avoided: []string{"b"}}
	admissible := []contracts.Action{
		{ID: "a"}, {ID: "b"}, {ID: "c"}, {ID: "d"},
	}

	got := actionIDs(Shape(p, admissible))
	want := []string{"c", "a", "d"}
	if !slices.Equal(got, want) {
		t.Errorf("Shape() = %v, want %v", got, want)
	}
}

func TestShapeNeverAddsActions(t *testing.T) {
	p := Persona{ID: "p", Preferred: []string{"not_admissible"}}
	admissible := []contracts.Action{{ID: "a"}, {ID: "b"}}

	got := actionIDs(Shape(p, admissible))
	if !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("Shape() = %v, want [a b]", got)
	}
}

func TestPersonasRecommendDifferentFirstActions(t *testing.T) {
	admissible := compatibility.Filter(declaredContext(), catalog.All()).Admissible

	first := map[string]string{}
	for _, p := range All() {
		shaped := Shape(p, admissible)
		if len(shaped) == 0 {
			t.Fatalf("%s: no action left after shaping", p.ID)
		}
		first[p.ID] = shaped[0].ID
	}

	want := map[string]string{"intense": "march_on_spot", "calm": "mobility_2m", "social": "walk_social"}
	for id, w := range want {
		if first[id] != w {
			t.Errorf("%s first action = %s, want %s", id, first[id], w)
		}
	}
}
