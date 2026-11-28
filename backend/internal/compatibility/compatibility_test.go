package compatibility

import (
	"slices"
	"testing"

	"github.com/forhumanz/smoll/backend/internal/catalog"
	"github.com/forhumanz/smoll/backend/internal/contracts"
)

func unknownContext() contracts.Context {
	return contracts.Context{
		TimeOfDay:       contracts.Unknown,
		Location:        contracts.Unknown,
		Availability:    contracts.Unknown,
		Energy:          contracts.Unknown,
		RecentActivity:  contracts.Unknown,
		OutdoorAccess:   contracts.Unknown,
		WithOtherPeople: contracts.Unknown,
	}
}

func actionIDs(actions []contracts.Action) []string {
	ids := make([]string, 0, len(actions))
	for _, a := range actions {
		ids = append(ids, a.ID)
	}
	return ids
}

func TestFilterWithUnknownSignalsKeepsOnlyShortLowIntensityIndoorActions(t *testing.T) {
	result := Filter(unknownContext(), catalog.All())

	want := []string{
		"walk_short", "walk_window", "hallway_walk", "water_break", "coffee_walk",
		"mobility_2m", "stretch_upper", "stretch_seated", "stretch_neck", "stand_up",
		"posture_reset", "breathing_pause", "ankle_circles",
	}
	if got := actionIDs(result.Admissible); !slices.Equal(got, want) {
		t.Errorf("admissible = %v\nwant %v", got, want)
	}
	if got := len(result.Admissible) + len(result.Rejected); got != len(catalog.All()) {
		t.Errorf("admissible + rejected = %d, want %d", got, len(catalog.All()))
	}
}

func TestFilterWithDeclaredSignalsAddsOutdoorAndSocialActions(t *testing.T) {
	ctx := unknownContext()
	ctx.OutdoorAccess = "yes"
	ctx.WithOtherPeople = "yes"
	ctx.Energy = "high"

	result := Filter(ctx, catalog.All())

	for _, want := range []string{"walk_outdoor", "walk_social", "stand_social"} {
		if !slices.Contains(actionIDs(result.Admissible), want) {
			t.Errorf("%s should be admissible with outdoor, social, available and high energy", want)
		}
	}
	// Actions needing hands-free, standing space or stairs stay rejected.
	for _, rejected := range []string{"walk_call", "squats_gentle", "stairs_easy"} {
		if slices.Contains(actionIDs(result.Admissible), rejected) {
			t.Errorf("%s admitted without a declared signal", rejected)
		}
	}
	if got := len(result.Admissible); got != 16 {
		t.Errorf("admissible count = %d, want 16", got)
	}
}

func TestFilterOutdoorOnlyActionRequiresOutdoorAccessYes(t *testing.T) {
	outdoorOnly := contracts.Action{ID: "outdoor_only", Location: []string{"outdoors"}}

	for _, value := range []string{contracts.Unknown, "no"} {
		ctx := unknownContext()
		ctx.OutdoorAccess = value

		result := Filter(ctx, []contracts.Action{outdoorOnly})
		if len(result.Admissible) != 0 {
			t.Errorf("outdoor_access=%q: outdoor-only action admitted", value)
		}
		if len(result.Rejected) != 1 || result.Rejected[0].ActionID != "outdoor_only" {
			t.Errorf("outdoor_access=%q: rejection = %+v, want outdoor_only", value, result.Rejected)
		}
	}
}

func TestFilterIndoorActionIgnoresOutdoorAccess(t *testing.T) {
	indoor := contracts.Action{ID: "indoor", Location: []string{"indoors"}, Intensity: "low"}

	for _, value := range []string{contracts.Unknown, "yes", "no"} {
		ctx := unknownContext()
		ctx.OutdoorAccess = value

		if got := len(Filter(ctx, []contracts.Action{indoor}).Admissible); got != 1 {
			t.Errorf("outdoor_access=%q: indoor action admissible count = %d, want 1", value, got)
		}
	}
}

func TestFilterNeedsOtherPersonRequiresYes(t *testing.T) {
	social := contracts.Action{
		ID:          "social",
		Location:    []string{"indoors"},
		Intensity:   "low",
		Constraints: []string{"needs_other_person"},
	}

	ctx := unknownContext()
	if got := len(Filter(ctx, []contracts.Action{social}).Admissible); got != 0 {
		t.Errorf("with_other_people=unknown: admissible = %d, want 0", got)
	}
	ctx.WithOtherPeople = "yes"
	if got := len(Filter(ctx, []contracts.Action{social}).Admissible); got != 1 {
		t.Errorf("with_other_people=yes: admissible = %d, want 1", got)
	}
}

func TestFilterStandingActionRequiresCanStandYes(t *testing.T) {
	standing := contracts.Action{
		ID:          "standing",
		Location:    []string{"indoors"},
		Intensity:   "low",
		Constraints: []string{"needs_standing_space"},
	}

	for value, want := range map[string]int{contracts.Unknown: 0, "no": 0, "yes": 1} {
		ctx := unknownContext()
		ctx.CanStand = value

		if got := len(Filter(ctx, []contracts.Action{standing}).Admissible); got != want {
			t.Errorf("can_stand=%q: admissible = %d, want %d", value, got, want)
		}
	}
}

func TestFilterRejectsUndeclaredConstraintsWithReason(t *testing.T) {
	ctx := unknownContext()
	ctx.WithOtherPeople = "yes"
	ctx.OutdoorAccess = "yes"

	for _, constraint := range []string{"needs_stairs", "needs_standing_space", "needs_hands_free", "something_unknown"} {
		action := contracts.Action{ID: "a", Location: []string{"indoors"}, Constraints: []string{constraint}}

		result := Filter(ctx, []contracts.Action{action})
		if len(result.Admissible) != 0 {
			t.Errorf("constraint %q: admitted without a declared signal", constraint)
		}
		if len(result.Rejected) != 1 || result.Rejected[0].Reason == "" {
			t.Errorf("constraint %q: rejection without reason: %+v", constraint, result.Rejected)
		}
	}
}

func TestFilterIntensityRequiresMediumOrHighEnergy(t *testing.T) {
	medium := contracts.Action{ID: "medium", Location: []string{"indoors"}, Intensity: "medium"}

	tests := []struct {
		energy string
		want   int
	}{
		{contracts.Unknown, 0},
		{"low", 0},
		{"medium", 1},
		{"high", 1},
	}
	for _, tt := range tests {
		ctx := unknownContext()
		ctx.Energy = tt.energy

		if got := len(Filter(ctx, []contracts.Action{medium}).Admissible); got != tt.want {
			t.Errorf("energy=%q: admissible = %d, want %d", tt.energy, got, tt.want)
		}
	}
}

func TestFilterLowIntensityIgnoresEnergy(t *testing.T) {
	low := contracts.Action{ID: "low", Location: []string{"indoors"}, Intensity: "low"}

	for _, energy := range []string{contracts.Unknown, "low", "medium", "high"} {
		ctx := unknownContext()
		ctx.Energy = energy

		if got := len(Filter(ctx, []contracts.Action{low}).Admissible); got != 1 {
			t.Errorf("energy=%q: low intensity admissible = %d, want 1", energy, got)
		}
	}
}

func TestFilterRejectsActionRequiringEquipment(t *testing.T) {
	withChair := contracts.Action{
		ID:        "with_chair",
		Location:  []string{"indoors"},
		Intensity: "low",
		Equipment: []string{"chair"},
	}

	ctx := unknownContext()
	ctx.OutdoorAccess = "yes"
	ctx.WithOtherPeople = "yes"
	ctx.Energy = "high"

	result := Filter(ctx, []contracts.Action{withChair})
	if len(result.Admissible) != 0 {
		t.Fatal("action requiring equipment admitted")
	}
	if len(result.Rejected) != 1 || result.Rejected[0].Reason == "" {
		t.Errorf("rejection = %+v, want one rejection with reason", result.Rejected)
	}
}

func TestFilterRejectsActionWithoutLocation(t *testing.T) {
	noLocation := contracts.Action{ID: "no_location", Intensity: "low", DurationMinutes: 1}

	ctx := unknownContext()
	ctx.OutdoorAccess = "yes"

	result := Filter(ctx, []contracts.Action{noLocation})
	if len(result.Admissible) != 0 {
		t.Fatal("action without location admitted even with outdoor_access=yes")
	}
	if len(result.Rejected) != 1 || result.Rejected[0].Reason == "" {
		t.Errorf("rejection = %+v, want one rejection with reason", result.Rejected)
	}
}
