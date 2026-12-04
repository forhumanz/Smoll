// Package compatibility applies the deterministic admissibility rules of the
// decision pipeline (Phase 1, T1.4). It runs before the LLM shortlist is
// validated and before the bandit, so no admissibility decision depends on a
// model output.
//
// Rules:
//   - An action must declare at least one location.
//   - An action must need no equipment.
//   - An action listing "indoors" is not gated by location.
//   - An action available only outdoors requires outdoor_access == "yes".
//   - needs_other_person requires with_other_people == "yes".
//   - Any other constraint, or an unknown constraint, cannot be verified from
//     the declared context and rejects the action.
//   - Unknown signals never make an action admissible.
package compatibility

import (
	"slices"

	"github.com/forhumanz/smoll/app/api/internal/contracts"
)

// Rejection records why an action was removed, for the decision trace.
type Rejection struct {
	ActionID string
	Reason   string
}

// Result is the outcome of Filter. Both slices keep the catalogue order.
type Result struct {
	Admissible []contracts.Action
	Rejected   []Rejection
}

// Filter splits actions into admissible and rejected ones for ctx. ctx must
// already be normalised by contextbuilder.Normalize.
func Filter(ctx contracts.Context, actions []contracts.Action) Result {
	var result Result
	for _, a := range actions {
		reason := rejectionReason(ctx, a)
		if reason == "" {
			result.Admissible = append(result.Admissible, a)
			continue
		}
		result.Rejected = append(result.Rejected, Rejection{ActionID: a.ID, Reason: reason})
	}
	return result
}

// rejectionReason returns an empty string when the action is admissible.
func rejectionReason(ctx contracts.Context, a contracts.Action) string {
	if len(a.Location) == 0 {
		return "no location declared"
	}
	if len(a.Equipment) != 0 {
		return "requires equipment, which activities must not need"
	}
	outdoorOnly := !slices.Contains(a.Location, "indoors")
	if outdoorOnly {
		if ctx.OutdoorAccess != "yes" {
			return "outdoors only, and outdoor_access is not yes"
		}
		if !outdoorWeatherAllowed(ctx.Weather) {
			return "outdoors only, and the weather is " + ctx.Weather
		}
		if ctx.Windy {
			return "outdoors only, and it is too windy"
		}
	}
	// Extreme temperatures make intense outdoor actions inadvisable.
	if outdoorOnly && ctx.Hot && a.Intensity == "medium" {
		return "outdoors only with medium intensity, and it is too hot"
	}
	if outdoorOnly && ctx.Cold && a.Intensity == "medium" {
		return "outdoors only with medium intensity, and it is too cold"
	}
	for _, c := range a.Constraints {
		switch c {
		case "needs_other_person":
			if ctx.WithOtherPeople != "yes" {
				return "requires another person, and with_other_people is not yes"
			}
		default:
			return "constraint " + c + " cannot be verified from the declared context"
		}
	}
	return ""
}

// outdoorWeatherAllowed reports whether the weather condition permits
// outdoor-only actions. Unknown weather never blocks outdoor actions
// (the caller decides via outdoor_access); only explicit bad weather does.
func outdoorWeatherAllowed(weather string) bool {
	switch weather {
	case "rainy", "snowy", "stormy":
		return false
	default:
		return true
	}
}
