package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/forhumanz/smoll/backend/internal/contracts"
)

func getJSON(router http.Handler, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestHistoryRequiresUserID(t *testing.T) {
	rec := getJSON(newDecisionRouter(), "/api/history")

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if got := decodeError(t, rec); got.Code != codeInvalidRequest {
		t.Fatalf("code = %q, want %q", got.Code, codeInvalidRequest)
	}
}

func TestHistoryListsDecisionsOfTheUser(t *testing.T) {
	router := newDecisionRouter()
	resp := requestDecision(t, router)

	rec := getJSON(router, "/api/history?user_id=demo-alex")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var got contracts.HistoryResponse
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode history: %v", err)
	}
	if got.UserID != "demo-alex" || len(got.Decisions) != 1 {
		t.Fatalf("history = %+v, want one decision for demo-alex", got)
	}
	if got.Decisions[0].DecisionID != resp.DecisionID {
		t.Fatalf("decision_id = %q, want %q", got.Decisions[0].DecisionID, resp.DecisionID)
	}
}

func TestHistoryIsEmptyArrayForNewUser(t *testing.T) {
	rec := getJSON(newDecisionRouter(), "/api/history?user_id=nobody")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"decisions":[]`) {
		t.Fatalf("body = %s, want an empty decisions array", rec.Body.String())
	}
}

func TestStatsRequiresUserID(t *testing.T) {
	rec := getJSON(newDecisionRouter(), "/api/stats")

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if got := decodeError(t, rec); got.Code != codeInvalidRequest {
		t.Fatalf("code = %q, want %q", got.Code, codeInvalidRequest)
	}
}

func TestStatsReflectsFeedback(t *testing.T) {
	router := newDecisionRouter()
	resp := requestDecision(t, router)
	selected := resp.PresentedActions[0].ID
	if rec := postJSON(router, "/api/feedback", `{"decision_id":"`+resp.DecisionID+
		`","response":"completed","selected_action_id":"`+selected+`"}`); rec.Code != http.StatusOK {
		t.Fatalf("feedback status = %d, body = %s", rec.Code, rec.Body.String())
	}

	rec := getJSON(router, "/api/stats?user_id=demo-alex")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var got contracts.StatsResponse
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode stats: %v", err)
	}
	if len(got.Params) != 1 {
		t.Fatalf("params = %+v, want the one updated action", got.Params)
	}
	p := got.Params[0]
	if p.ActionID != selected || p.Alpha != 2 || p.Beta != 1 {
		t.Fatalf("params[0] = %+v, want %s with alpha 2 beta 1", p, selected)
	}
}

func TestStatsIsEmptyArrayForNewUser(t *testing.T) {
	rec := getJSON(newDecisionRouter(), "/api/stats?user_id=nobody")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"params":[]`) {
		t.Fatalf("body = %s, want an empty params array", rec.Body.String())
	}
}
