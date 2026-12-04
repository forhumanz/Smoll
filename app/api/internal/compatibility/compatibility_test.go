package compatibility

import (
	"slices"
	"testing"

	"github.com/forhumanz/smoll/app/api/internal/catalog"
	"github.com/forhumanz/smoll/app/api/internal/contracts"
)

func unknownContext() contracts.Context {
	return contracts.Context{
		TimeOfDay:       contracts.Unknown,
		Location:        contracts.Unknown,
		Availability:    contracts.Unknown,
		RecentActivity:  contracts.Unknown,
		OutdoorAccess:   contracts.Unknown,
		WithOtherPeople: contracts.Unknown,
		Weather:         contracts.Unknown,
	}
}

func actionIDs(actions []contracts.Action) []string {
	ids := make([]string, 0, len(actions))
	for _, a := range actions {
		ids = append(ids, a.ID)
	}
	return ids
}

func TestFilterWithUnknownSignalsKeepsOnlyIndoorActionsWithoutExternalNeeds(t *testing.T) {
	result := Filter(unknownContext(), catalog.All())

	want := []string{
		"walk_short", "walk_window", "hallway_walk", "water_break", "coffee_walk",
		"mobility_2m", "stretch_upper", "stretch_lower", "stretch_seated", "stretch_neck",
		"stand_up", "posture_reset", "breathing_pause", "march_on_spot", "calf_raises",
		"sit_to_stand", "squats_gentle", "lunges_gentle", "dance_short", "ankle_circles",
		"jumping_jacks", "high_knees", "wall_pushups", "shadow_boxing", "shoulder_rolls",
		"wrist_stretch", "seated_twist", "slow_walk", "text_while_standing",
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

	result := Filter(ctx, catalog.All())

	for _, want := range []string{"walk_outdoor", "walk_social", "stand_social"} {
		if !slices.Contains(actionIDs(result.Admissible), want) {
			t.Errorf("%s should be admissible with outdoor and social signals", want)
		}
	}
	// Actions needing hands-free or stairs stay rejected.
	for _, rejected := range []string{"walk_call", "stairs_easy"} {
		if slices.Contains(actionIDs(result.Admissible), rejected) {
			t.Errorf("%s admitted without a declared signal", rejected)
		}
	}
	if got := len(result.Admissible); got != 35 {
		t.Errorf("admissible count = %d, want 35", got)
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

func TestFilterRejectsUndeclaredConstraintsWithReason(t *testing.T) {
	ctx := unknownContext()
	ctx.WithOtherPeople = "yes"
	ctx.OutdoorAccess = "yes"

	for _, constraint := range []string{"needs_stairs", "needs_hands_free", "something_unknown"} {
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

func TestFilterDoesNotGateActionsByIntensity(t *testing.T) {
	medium := contracts.Action{ID: "medium", Location: []string{"indoors"}, Intensity: "medium"}

	if got := len(Filter(unknownContext(), []contracts.Action{medium}).Admissible); got != 1 {
		t.Errorf("medium intensity with unknown signals: admissible = %d, want 1", got)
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

func TestFilterRejectsOutdoorActionWhenWeatherIsBad(t *testing.T) {
	outdoorOnly := contracts.Action{ID: "walk_outdoor", Location: []string{"outdoors"}}

	for _, weather := range []string{"rainy", "snowy", "stormy"} {
		ctx := unknownContext()
		ctx.OutdoorAccess = "yes"
		ctx.Weather = weather

		result := Filter(ctx, []contracts.Action{outdoorOnly})
		if len(result.Admissible) != 0 {
			t.Errorf("weather=%s: outdoor-only action admitted despite bad weather", weather)
		}
		if len(result.Rejected) != 1 {
			t.Errorf("weather=%s: rejected count = %d, want 1", weather, len(result.Rejected))
		}
	}
}

func TestFilterAllowsOutdoorActionWhenWeatherIsGood(t *testing.T) {
	outdoorOnly := contracts.Action{ID: "walk_outdoor", Location: []string{"outdoors"}}

	for _, weather := range []string{"sunny", "cloudy", contracts.Unknown} {
		ctx := unknownContext()
		ctx.OutdoorAccess = "yes"
		ctx.Weather = weather

		if got := len(Filter(ctx, []contracts.Action{outdoorOnly}).Admissible); got != 1 {
			t.Errorf("weather=%s: admissible = %d, want 1", weather, got)
		}
	}
}

func TestFilterRejectsOutdoorActionWhenWindy(t *testing.T) {
	outdoorOnly := contracts.Action{ID: "walk_outdoor", Location: []string{"outdoors"}}

	ctx := unknownContext()
	ctx.OutdoorAccess = "yes"
	ctx.Weather = "sunny"
	ctx.Windy = true

	result := Filter(ctx, []contracts.Action{outdoorOnly})
	if len(result.Admissible) != 0 {
		t.Error("outdoor-only action admitted despite windy=true")
	}
}

func TestFilterRejectsIntenseOutdoorWhenHot(t *testing.T) {
	intense := contracts.Action{ID: "sprint", Location: []string{"outdoors"}, Intensity: "medium"}
	gentle := contracts.Action{ID: "walk", Location: []string{"outdoors"}, Intensity: "low"}

	ctx := unknownContext()
	ctx.OutdoorAccess = "yes"
	ctx.Weather = "sunny"
	ctx.Hot = true

	result := Filter(ctx, []contracts.Action{intense, gentle})
	ids := actionIDs(result.Admissible)
	if slices.Contains(ids, "sprint") {
		t.Error("medium-intensity outdoor action admitted when hot=true")
	}
	if !slices.Contains(ids, "walk") {
		t.Error("low-intensity outdoor action should still be admissible when hot=true")
	}
}

func TestFilterRejectsIntenseOutdoorWhenCold(t *testing.T) {
	intense := contracts.Action{ID: "sprint", Location: []string{"outdoors"}, Intensity: "medium"}

	ctx := unknownContext()
	ctx.OutdoorAccess = "yes"
	ctx.Weather = "cloudy"
	ctx.Cold = true

	result := Filter(ctx, []contracts.Action{intense})
	if len(result.Admissible) != 0 {
		t.Error("medium-intensity outdoor action admitted when cold=true")
	}
}
