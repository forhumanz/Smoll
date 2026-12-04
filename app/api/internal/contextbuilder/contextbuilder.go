// Package contextbuilder normalises the context sent with a decision request.
// Absent signals become contracts.Unknown; values outside the admissible list
// are rejected rather than guessed.
package contextbuilder

import (
	"fmt"

	"github.com/forhumanz/smoll/app/api/internal/contracts"
)

// ValidationError identifies the context field that failed validation.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Message)
}

var (
	timeOfDayValues      = []string{"morning", "afternoon", "evening", "night"}
	locationValues       = []string{"office", "home", "other"}
	availabilityValues   = []string{"available", "busy"}
	recentActivityValues = []string{"none", "light", "moderate"}
	yesNoValues          = []string{"yes", "no"}
	weatherValues        = []string{"sunny", "cloudy", "rainy", "snowy", "stormy"}
)

// Normalize returns a copy of ctx with every signal validated. Empty strings
// and "unknown" are normalised to contracts.Unknown. A nil SedentaryMinutes
// stays nil (absent).
func Normalize(ctx contracts.Context) (contracts.Context, error) {
	var (
		out contracts.Context
		err error
	)
	out.SedentaryMinutes = ctx.SedentaryMinutes

	if out.TimeOfDay, err = normalizeEnum("time_of_day", ctx.TimeOfDay, timeOfDayValues); err != nil {
		return contracts.Context{}, err
	}
	if out.Location, err = normalizeEnum("location", ctx.Location, locationValues); err != nil {
		return contracts.Context{}, err
	}
	if out.Availability, err = normalizeEnum("availability", ctx.Availability, availabilityValues); err != nil {
		return contracts.Context{}, err
	}
	if out.RecentActivity, err = normalizeEnum("recent_activity", ctx.RecentActivity, recentActivityValues); err != nil {
		return contracts.Context{}, err
	}
	if out.OutdoorAccess, err = normalizeEnum("outdoor_access", ctx.OutdoorAccess, yesNoValues); err != nil {
		return contracts.Context{}, err
	}
	if out.WithOtherPeople, err = normalizeEnum("with_other_people", ctx.WithOtherPeople, yesNoValues); err != nil {
		return contracts.Context{}, err
	}
	if out.Weather, err = normalizeEnum("weather", ctx.Weather, weatherValues); err != nil {
		return contracts.Context{}, err
	}
	out.Hot = ctx.Hot
	out.Cold = ctx.Cold
	out.Windy = ctx.Windy

	if ctx.SedentaryMinutes != nil && *ctx.SedentaryMinutes < 0 {
		return contracts.Context{}, &ValidationError{
			Field:   "sedentary_minutes",
			Message: "must be greater than or equal to 0",
		}
	}

	return out, nil
}

func normalizeEnum(field, value string, allowed []string) (string, error) {
	if value == "" || value == contracts.Unknown {
		return contracts.Unknown, nil
	}
	for _, a := range allowed {
		if value == a {
			return value, nil
		}
	}
	return "", &ValidationError{
		Field:   field,
		Message: fmt.Sprintf("%q is not an allowed value", value),
	}
}
