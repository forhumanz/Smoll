package contextbuilder

import (
	"errors"
	"testing"

	"github.com/forhumanz/smoll/app/api/internal/contracts"
)

func intPtr(v int) *int { return &v }

func validContext() contracts.Context {
	return contracts.Context{
		TimeOfDay:        "afternoon",
		Location:         "office",
		Availability:     "available",
		SedentaryMinutes: intPtr(90),
		RecentActivity:   "none",
		OutdoorAccess:    "yes",
		WithOtherPeople:  "no",
	}
}

func TestNormalizeAcceptsValidContext(t *testing.T) {
	in := validContext()

	got, err := Normalize(in)
	if err != nil {
		t.Fatalf("Normalize() unexpected error: %v", err)
	}
	if got.TimeOfDay != "afternoon" || got.Location != "office" ||
		got.Availability != "available" ||
		got.RecentActivity != "none" || got.OutdoorAccess != "yes" ||
		got.WithOtherPeople != "no" {
		t.Errorf("Normalize() changed valid values: %+v", got)
	}
	if got.SedentaryMinutes == nil || *got.SedentaryMinutes != 90 {
		t.Errorf("SedentaryMinutes = %v, want 90", got.SedentaryMinutes)
	}
}

func TestNormalizeMapsEmptyAndUnknownToUnknown(t *testing.T) {
	in := contracts.Context{
		TimeOfDay:       "",
		Location:        contracts.Unknown,
		Availability:    "",
		RecentActivity:  "",
		OutdoorAccess:   "",
		WithOtherPeople: contracts.Unknown,
	}

	got, err := Normalize(in)
	if err != nil {
		t.Fatalf("Normalize() unexpected error: %v", err)
	}
	for name, value := range map[string]string{
		"time_of_day":       got.TimeOfDay,
		"location":          got.Location,
		"availability":      got.Availability,
		"recent_activity":   got.RecentActivity,
		"outdoor_access":    got.OutdoorAccess,
		"with_other_people": got.WithOtherPeople,
	} {
		if value != contracts.Unknown {
			t.Errorf("%s = %q, want %q", name, value, contracts.Unknown)
		}
	}
	if got.SedentaryMinutes != nil {
		t.Errorf("SedentaryMinutes = %v, want nil (absent)", *got.SedentaryMinutes)
	}
}

func TestNormalizeAcceptsZeroSedentaryMinutes(t *testing.T) {
	in := validContext()
	in.SedentaryMinutes = intPtr(0)

	got, err := Normalize(in)
	if err != nil {
		t.Fatalf("Normalize() unexpected error: %v", err)
	}
	if got.SedentaryMinutes == nil || *got.SedentaryMinutes != 0 {
		t.Errorf("SedentaryMinutes = %v, want 0", got.SedentaryMinutes)
	}
}

func TestNormalizeAcceptsValidWeather(t *testing.T) {
	for _, w := range []string{"sunny", "cloudy", "rainy", "snowy", "stormy"} {
		in := validContext()
		in.Weather = w
		got, err := Normalize(in)
		if err != nil {
			t.Fatalf("Normalize(weather=%s) error: %v", w, err)
		}
		if got.Weather != w {
			t.Errorf("Weather = %q, want %q", got.Weather, w)
		}
	}
}

func TestNormalizeMapsEmptyWeatherToUnknown(t *testing.T) {
	in := validContext()
	in.Weather = ""
	got, err := Normalize(in)
	if err != nil {
		t.Fatalf("Normalize() error: %v", err)
	}
	if got.Weather != contracts.Unknown {
		t.Errorf("Weather = %q, want %q", got.Weather, contracts.Unknown)
	}
}

func TestNormalizeRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name      string
		mutate    func(*contracts.Context)
		wantField string
	}{
		{
			name:      "unknown time_of_day",
			mutate:    func(c *contracts.Context) { c.TimeOfDay = "noon" },
			wantField: "time_of_day",
		},
		{
			name:      "unknown location",
			mutate:    func(c *contracts.Context) { c.Location = "gym" },
			wantField: "location",
		},
		{
			name:      "unknown availability",
			mutate:    func(c *contracts.Context) { c.Availability = "maybe" },
			wantField: "availability",
		},
		{
			name:      "unknown recent_activity",
			mutate:    func(c *contracts.Context) { c.RecentActivity = "running" },
			wantField: "recent_activity",
		},
		{
			name:      "case-sensitive value rejected",
			mutate:    func(c *contracts.Context) { c.Location = "Office" },
			wantField: "location",
		},
		{
			name:      "negative sedentary_minutes",
			mutate:    func(c *contracts.Context) { c.SedentaryMinutes = intPtr(-1) },
			wantField: "sedentary_minutes",
		},
		{
			name:      "outdoor_access not yes/no",
			mutate:    func(c *contracts.Context) { c.OutdoorAccess = "maybe" },
			wantField: "outdoor_access",
		},
		{
			name:      "with_other_people not yes/no",
			mutate:    func(c *contracts.Context) { c.WithOtherPeople = "sometimes" },
			wantField: "with_other_people",
		},
		{
			name:      "invalid weather value",
			mutate:    func(c *contracts.Context) { c.Weather = "foggy" },
			wantField: "weather",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := validContext()
			tt.mutate(&in)

			_, err := Normalize(in)

			var verr *ValidationError
			if !errors.As(err, &verr) {
				t.Fatalf("Normalize() error = %v, want *ValidationError", err)
			}
			if verr.Field != tt.wantField {
				t.Errorf("Field = %q, want %q", verr.Field, tt.wantField)
			}
		})
	}
}
