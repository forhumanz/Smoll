package bandit

import "fmt"

// presentedCount is the number of actions shown to the user per decision
// (runbook section 2, step C).
const presentedCount = 2

// SelectPresented returns the presentedCount actions to show. draws must
// already be sorted from highest to lowest, as returned by ThompsonDraws.
//
// The first action is the highest draw. The second is the highest remaining
// draw whose primary category differs from the first (diversity rule); when
// every remaining action shares that category, it is the highest remaining
// draw, so the selection never fails because of the rule. A repeated action ID
// is skipped, so the presented options never repeat the same action. A draw
// with an empty Category never conflicts.
func SelectPresented(draws []Draw) ([]Draw, error) {
	distinct := make([]Draw, 0, len(draws))
	seen := make(map[string]bool, len(draws))
	for _, d := range draws {
		if seen[d.ActionID] {
			continue
		}
		seen[d.ActionID] = true
		distinct = append(distinct, d)
	}
	if len(distinct) < presentedCount {
		return nil, fmt.Errorf("need %d distinct actions, got %d", presentedCount, len(distinct))
	}

	first := distinct[0]
	for _, d := range distinct[1:] {
		if first.Category == "" || d.Category == "" || d.Category != first.Category {
			return []Draw{first, d}, nil
		}
	}
	return []Draw{first, distinct[1]}, nil
}
