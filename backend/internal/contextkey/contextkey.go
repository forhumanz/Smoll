// Package contextkey builds the discrete context key used to index the Beta
// parameters of the bandit. The key combines location, time of day and a
// sedentary bucket with thresholds of 60 and 120 minutes.
package contextkey

import (
	"strings"

	"github.com/forhumanz/smoll/backend/internal/contracts"
)

const (
	// shortBelowMinutes: sedentary durations below this value are "short".
	shortBelowMinutes = 60
	// longFromMinutes: sedentary durations from this value are "long".
	longFromMinutes = 120
)

// SedentaryBucket maps sedentary minutes to short, medium, long, or unknown
// when the duration is absent.
func SedentaryBucket(minutes *int) string {
	switch {
	case minutes == nil:
		return contracts.Unknown
	case *minutes < shortBelowMinutes:
		return "short"
	case *minutes < longFromMinutes:
		return "medium"
	default:
		return "long"
	}
}

// Key returns "location|time_of_day|sedentary_bucket" for a context already
// normalised by contextbuilder.Normalize.
func Key(ctx contracts.Context) string {
	return strings.Join([]string{
		ctx.Location,
		ctx.TimeOfDay,
		SedentaryBucket(ctx.SedentaryMinutes),
	}, "|")
}
