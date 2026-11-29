package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/forhumanz/smoll/app/api/internal/contracts"
)

func decodeBody[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var v T
	if err := json.NewDecoder(rec.Body).Decode(&v); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return v
}

func feedback(t *testing.T, router http.Handler, decisionID, response, actionID string) {
	t.Helper()
	body := `{"decision_id":"` + decisionID + `","response":"` + response + `","selected_action_id":"` + actionID + `"}`
	if rec := postJSON(router, "/api/feedback", body); rec.Code != http.StatusOK {
		t.Fatalf("feedback status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func statsFor(t *testing.T, router http.Handler, contextKey, actionID string) contracts.BetaParams {
	t.Helper()
	stats := decodeBody[contracts.StatsResponse](t, getJSON(router, "/api/stats?user_id=demo-alex"))
	for _, p := range stats.Params {
		if p.ContextKey == contextKey && p.ActionID == actionID {
			return contracts.BetaParams{Alpha: p.Alpha, Beta: p.Beta}
		}
	}
	return contracts.BetaParams{Alpha: 1, Beta: 1}
}

// TestFullLoopThroughTheAPI runs the demo loop over HTTP, without the LLM:
// reset, decision, completed feedback (alpha), a second decision in the same
// context that avoids the actions just shown, declined feedback (beta), and the
// trace and history that expose it.
func TestFullLoopThroughTheAPI(t *testing.T) {
	router := newDemoRouter(true)
	if rec := postEmpty(router, "/api/demo/reset"); rec.Code != http.StatusOK {
		t.Fatalf("reset status = %d", rec.Code)
	}

	first := decodeBody[contracts.DecisionResponse](t, postJSON(router, "/api/decision", validDecisionBody))
	if len(first.CandidateActions) != 5 || len(first.PresentedActions) != 2 ||
		first.PresentedActions[0].ID == first.PresentedActions[1].ID {
		t.Fatalf("first decision = %+v, want 5 candidates and 2 distinct actions", first)
	}
	if first.Trace.LLMUsed || first.Trace.FallbackReason != "llm_disabled" {
		t.Fatalf("trace llm_used=%v fallback_reason=%q, want false and llm_disabled",
			first.Trace.LLMUsed, first.Trace.FallbackReason)
	}
	key := first.Trace.ContextKey
	done := first.PresentedActions[0].ID
	refused := first.PresentedActions[1].ID

	feedback(t, router, first.DecisionID, "completed", done)
	if got := statsFor(t, router, key, done); got.Alpha != 2 || got.Beta != 1 {
		t.Fatalf("after completed, %s = %+v, want alpha 2 beta 1", done, got)
	}

	second := decodeBody[contracts.DecisionResponse](t, postJSON(router, "/api/decision", validDecisionBody))
	if second.Trace.ContextKey != key {
		t.Fatalf("second context_key = %q, want %q", second.Trace.ContextKey, key)
	}
	if !slices.Equal(second.Trace.RecentActionIDs, []string{done, refused}) {
		t.Fatalf("recent_action_ids = %v, want the actions of the first decision", second.Trace.RecentActionIDs)
	}
	for _, id := range []string{done, refused} {
		if slices.Contains(second.CandidateActions, id) {
			t.Fatalf("second candidates %v repeat the recent action %q", second.CandidateActions, id)
		}
	}

	feedback(t, router, second.DecisionID, "declined", second.PresentedActions[1].ID)
	if got := statsFor(t, router, key, second.PresentedActions[1].ID); got.Alpha != 1 || got.Beta != 2 {
		t.Fatalf("after declined, %s = %+v, want alpha 1 beta 2", second.PresentedActions[1].ID, got)
	}

	history := decodeBody[contracts.HistoryResponse](t, getJSON(router, "/api/history?user_id=demo-alex"))
	if len(history.Decisions) != 2 || history.Decisions[0].DecisionID != second.DecisionID {
		t.Fatalf("history = %+v, want the two decisions, newest first", history.Decisions)
	}
	oldest := history.Decisions[1].Trace
	if oldest.Feedback == nil || oldest.Feedback.Response != contracts.ResponseCompleted || oldest.BetaAfter[done].Alpha != 2 {
		t.Fatalf("first decision trace = %+v, want completed feedback and beta_after alpha 2", oldest)
	}
}
