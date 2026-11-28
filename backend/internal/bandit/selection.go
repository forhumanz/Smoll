package bandit

import "fmt"

// presentedCount is the number of actions shown to the user per decision
// (runbook section 2, step C).
const presentedCount = 2

// SelectPresented returns the presentedCount highest draws whose action IDs are
// distinct. draws must already be sorted from highest to lowest, as returned by
// ThompsonDraws. A repeated action ID is skipped, so the presented options
// never repeat the same action.
func SelectPresented(draws []Draw) ([]Draw, error) {
	selected := make([]Draw, 0, presentedCount)
	seen := make(map[string]bool, presentedCount)
	for _, d := range draws {
		if seen[d.ActionID] {
			continue
		}
		seen[d.ActionID] = true
		selected = append(selected, d)
		if len(selected) == presentedCount {
			return selected, nil
		}
	}
	return nil, fmt.Errorf("need %d distinct actions, got %d", presentedCount, len(selected))
}
