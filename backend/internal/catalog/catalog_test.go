package catalog

import (
	"regexp"
	"testing"
)

const (
	expectedSize       = 25
	maxActivityMinutes = 5
)

var (
	idPattern        = regexp.MustCompile(`^[a-z]+(_[a-z0-9]+)*$`)
	allowedLocation  = map[string]bool{"indoors": true, "outdoors": true}
	allowedIntensity = map[string]bool{"low": true, "medium": true}
)

func TestCatalogSize(t *testing.T) {
	if got := len(All()); got != expectedSize {
		t.Errorf("catalogue size = %d, want %d", got, expectedSize)
	}
}

func TestCatalogIDsAreUniqueAndStable(t *testing.T) {
	seen := map[string]bool{}
	for _, a := range All() {
		if !idPattern.MatchString(a.ID) {
			t.Errorf("ID %q must be lowercase snake_case", a.ID)
		}
		if seen[a.ID] {
			t.Errorf("duplicate ID %q", a.ID)
		}
		seen[a.ID] = true
	}
}

func TestCatalogEntriesAreComplete(t *testing.T) {
	for _, a := range All() {
		if a.Title == "" {
			t.Errorf("%s: empty title", a.ID)
		}
		if a.Description == "" {
			t.Errorf("%s: empty description", a.ID)
		}
		if a.DurationMinutes <= 0 || a.DurationMinutes > maxActivityMinutes {
			t.Errorf("%s: duration_minutes = %d, want between 1 and %d", a.ID, a.DurationMinutes, maxActivityMinutes)
		}
		if len(a.Location) == 0 {
			t.Errorf("%s: no location", a.ID)
		}
		for _, l := range a.Location {
			if !allowedLocation[l] {
				t.Errorf("%s: location %q not allowed", a.ID, l)
			}
		}
		if !allowedIntensity[a.Intensity] {
			t.Errorf("%s: intensity %q not allowed", a.ID, a.Intensity)
		}
		if len(a.Categories) == 0 {
			t.Errorf("%s: no categories", a.ID)
		}
	}
}

func TestCatalogRequiresNoEquipment(t *testing.T) {
	for _, a := range All() {
		if len(a.Equipment) != 0 {
			t.Errorf("%s: requires equipment %v; activities must need no equipment", a.ID, a.Equipment)
		}
	}
}

func TestCatalogContainsRunbookExampleIDs(t *testing.T) {
	ids := map[string]bool{}
	for _, a := range All() {
		ids[a.ID] = true
	}
	for _, want := range []string{"walk_short", "mobility_2m", "water_break", "stairs_easy", "stretch_upper"} {
		if !ids[want] {
			t.Errorf("missing runbook example ID %q", want)
		}
	}
}

func TestAllReturnsIndependentSlices(t *testing.T) {
	first := All()
	first[0].Title = "modified"

	if got := All()[0].Title; got == "modified" {
		t.Error("All() shares state between calls; mutation leaked into the catalogue")
	}
}
