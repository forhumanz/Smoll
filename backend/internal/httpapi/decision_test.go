package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/forhumanz/smoll/backend/internal/contracts"
	"github.com/forhumanz/smoll/backend/internal/decision"
	"github.com/forhumanz/smoll/backend/internal/store"
	rand "math/rand/v2"
)

const validDecisionBody = `{
  "user_id": "demo-alex",
  "context": {
    "location": "office",
    "time_of_day": "afternoon",
    "sedentary_minutes": 90,
    "availability": "available",
    "energy": "medium",
    "recent_activity": "none"
  }
}`

func newDecisionRouter() http.Handler {
	memory := store.NewMemory()
	svc := decision.NewService(decision.DeterministicSource{}, memory, rand.New(rand.NewPCG(1, 2)))
	return NewRouter(Deps{Decisions: svc, Store: memory})
}

func postJSON(router http.Handler, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func decodeError(t *testing.T, rec *httptest.ResponseRecorder) contracts.APIError {
	t.Helper()
	var apiErr contracts.APIError
	if err := json.NewDecoder(rec.Body).Decode(&apiErr); err != nil {
		t.Fatalf("decode error body: %v", err)
	}
	return apiErr
}

func requestDecision(t *testing.T, router http.Handler) contracts.DecisionResponse {
	t.Helper()
	rec := postJSON(router, "/api/decision", validDecisionBody)
	if rec.Code != http.StatusOK {
		t.Fatalf("decision status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var resp contracts.DecisionResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode decision: %v", err)
	}
	return resp
}

func TestDecisionReturnsTwoPresentedActions(t *testing.T) {
	resp := requestDecision(t, newDecisionRouter())

	if resp.DecisionID == "" {
		t.Fatal("decision_id is empty")
	}
	if len(resp.PresentedActions) != 2 || len(resp.CandidateActions) != 5 {
		t.Fatalf("presented = %d, candidates = %d, want 2 and 5",
			len(resp.PresentedActions), len(resp.CandidateActions))
	}
}

func TestFeedbackRecordsTheOutcome(t *testing.T) {
	router := newDecisionRouter()
	resp := requestDecision(t, router)

	rec := postJSON(router, "/api/feedback", `{
  "decision_id": "`+resp.DecisionID+`",
  "response": "completed",
  "selected_action_id": "`+resp.PresentedActions[0].ID+`"
}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("feedback status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var ack contracts.FeedbackAck
	if err := json.NewDecoder(rec.Body).Decode(&ack); err != nil {
		t.Fatalf("decode ack: %v", err)
	}
	if ack.DecisionID != resp.DecisionID || ack.Feedback.Response != contracts.ResponseCompleted {
		t.Fatalf("ack = %+v", ack)
	}
}

func TestFeedbackOnUnknownDecisionIsNotFound(t *testing.T) {
	rec := postJSON(newDecisionRouter(), "/api/feedback",
		`{"decision_id": "missing", "response": "completed", "selected_action_id": "walk_short"}`)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if got := decodeError(t, rec); got.Code != codeNotFound {
		t.Fatalf("code = %q, want %q", got.Code, codeNotFound)
	}
}

func TestSecondFeedbackIsRejected(t *testing.T) {
	router := newDecisionRouter()
	resp := requestDecision(t, router)
	body := `{"decision_id": "` + resp.DecisionID + `", "response": "completed", "selected_action_id": "` +
		resp.PresentedActions[0].ID + `"}`
	if rec := postJSON(router, "/api/feedback", body); rec.Code != http.StatusOK {
		t.Fatalf("first feedback status = %d", rec.Code)
	}

	rec := postJSON(router, "/api/feedback", body)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("second feedback status = %d, want 400", rec.Code)
	}
	if got := decodeError(t, rec); got.Code != codeInvalidRequest {
		t.Fatalf("code = %q, want %q", got.Code, codeInvalidRequest)
	}
}

func TestBadRequestsAreRejectedWithInvalidRequest(t *testing.T) {
	cases := map[string]struct {
		path string
		body string
	}{
		"malformed JSON":               {"/api/decision", `{"user_id": `},
		"unknown field":                {"/api/decision", `{"user_id": "demo-alex", "context": {}, "extra": 1}`},
		"trailing data":                {"/api/decision", validDecisionBody + ` {}`},
		"missing user_id":              {"/api/decision", strings.Replace(validDecisionBody, `"demo-alex"`, `""`, 1)},
		"unknown persona":              {"/api/decision", strings.Replace(validDecisionBody, `"demo-alex"`, `"demo-alex", "persona_id": "athlete"`, 1)},
		"invalid location":             {"/api/decision", strings.Replace(validDecisionBody, `"office"`, `"mars"`, 1)},
		"feedback without decision_id": {"/api/feedback", `{"response": "completed"}`},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			rec := postJSON(newDecisionRouter(), c.path, c.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
			}
			if got := decodeError(t, rec); got.Code != codeInvalidRequest {
				t.Fatalf("code = %q, want %q", got.Code, codeInvalidRequest)
			}
		})
	}
}
