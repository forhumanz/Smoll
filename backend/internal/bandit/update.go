package bandit

import (
	"fmt"

	"github.com/forhumanz/smoll/backend/internal/contracts"
)

// priorParams is the initial Beta state of every (user, context_key, action).
var priorParams = contracts.BetaParams{Alpha: 1, Beta: 1}

// PriorParams returns the initial Beta state used for an action with no stored
// parameters.
func PriorParams() contracts.BetaParams {
	return priorParams
}

// Update is the change applied to one action's Beta parameters.
type Update struct {
	ActionID string
	Params   contracts.BetaParams
}

// ApplyFeedback updates params, the Beta parameters of one (user, context_key)
// keyed by action ID, from a feedback event. It follows the reward rule in
// docs/api-contract.md:
//   - completed with selected_action_id: alpha += 1 for that action;
//   - declined with selected_action_id: beta += 1 for that action only;
//   - selected, expired, or any feedback without selected_action_id: no update.
//
// changed reports whether an update was applied. Actions missing from params
// start at the prior (alpha = 1, beta = 1). An unknown response is an error and
// leaves params unchanged.
func ApplyFeedback(params map[string]contracts.BetaParams, fb contracts.FeedbackRequest) (update Update, changed bool, err error) {
	switch fb.Response {
	case contracts.ResponseCompleted, contracts.ResponseDeclined:
		// Handled below.
	case contracts.ResponseSelected, contracts.ResponseExpired:
		return Update{}, false, nil
	default:
		return Update{}, false, fmt.Errorf("unknown feedback response %q", fb.Response)
	}

	if fb.SelectedActionID == "" {
		return Update{}, false, nil
	}

	p, ok := params[fb.SelectedActionID]
	if !ok {
		p = priorParams
	}
	if fb.Response == contracts.ResponseCompleted {
		p.Alpha++
	} else {
		p.Beta++
	}
	params[fb.SelectedActionID] = p

	return Update{ActionID: fb.SelectedActionID, Params: p}, true, nil
}
