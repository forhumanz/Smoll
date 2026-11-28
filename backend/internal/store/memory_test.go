package store

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/forhumanz/smoll/backend/internal/bandit"
	"github.com/forhumanz/smoll/backend/internal/contracts"
	"github.com/forhumanz/smoll/backend/internal/decision"
)

var _ Store = (*Memory)(nil)
var _ decision.ParamsStore = (*Memory)(nil)

const testContextKey = "office|afternoon|medium"

var testTime = time.Date(2026, time.November, 28, 14, 30, 0, 0, time.FixedZone("CET", 3600))

// savedDecision stores a decision whose candidates are a..e and whose
// presented actions are a and b.
func savedDecision(t *testing.T, s *Memory, id string) {
	t.Helper()
	candidates := []string{"a", "b", "c", "d", "e"}
	before := make(map[string]contracts.BetaParams, len(candidates))
	for _, c := range candidates {
		before[c] = bandit.PriorParams()
	}
	err := s.SaveDecision("demo-alex", contracts.DecisionResponse{
		DecisionID:       id,
		CandidateActions: candidates,
		Trace: contracts.DecisionTrace{
			ContextKey:   testContextKey,
			CandidateIDs: candidates,
			ValidatedIDs: candidates,
			BetaBefore:   before,
			SelectedIDs:  []string{"a", "b"},
		},
	}, testTime)
	if err != nil {
		t.Fatalf("save decision %q: %v", id, err)
	}
}

func TestParamsReturnsEmptyForUnknownModel(t *testing.T) {
	s := NewMemory()

	got, err := s.Params("demo-alex", testContextKey)
	if err != nil {
		t.Fatalf("params: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("params = %v, want empty", got)
	}
}

func TestSaveDecisionRejectsDuplicateID(t *testing.T) {
	s := NewMemory()
	savedDecision(t, s, "decision-1")

	err := s.SaveDecision("demo-alex", contracts.DecisionResponse{DecisionID: "decision-1"}, testTime)
	if err == nil {
		t.Fatal("second save of decision-1: want error")
	}
}

func TestCompletedFeedbackIncrementsAlpha(t *testing.T) {
	s := NewMemory()
	savedDecision(t, s, "decision-1")

	ack, err := s.ApplyFeedback(contracts.FeedbackRequest{
		DecisionID:       "decision-1",
		Response:         contracts.ResponseCompleted,
		SelectedActionID: "a",
	}, testTime)
	if err != nil {
		t.Fatalf("feedback: %v", err)
	}
	if ack.DecisionID != "decision-1" || ack.Feedback.Response != contracts.ResponseCompleted {
		t.Fatalf("ack = %+v", ack)
	}

	params, err := s.Params("demo-alex", testContextKey)
	if err != nil {
		t.Fatalf("params: %v", err)
	}
	if params["a"] != (contracts.BetaParams{Alpha: 2, Beta: 1}) {
		t.Fatalf("params[a] = %+v, want alpha=2 beta=1", params["a"])
	}
	if _, ok := params["b"]; ok {
		t.Fatal("params[b] changed, want only the selected action")
	}
}

func TestDeclinedFeedbackIncrementsBetaForSelectedOnly(t *testing.T) {
	s := NewMemory()
	savedDecision(t, s, "decision-1")

	_, err := s.ApplyFeedback(contracts.FeedbackRequest{
		DecisionID:       "decision-1",
		Response:         contracts.ResponseDeclined,
		SelectedActionID: "b",
	}, testTime)
	if err != nil {
		t.Fatalf("feedback: %v", err)
	}

	params, err := s.Params("demo-alex", testContextKey)
	if err != nil {
		t.Fatalf("params: %v", err)
	}
	if params["b"] != (contracts.BetaParams{Alpha: 1, Beta: 2}) {
		t.Fatalf("params[b] = %+v, want alpha=1 beta=2", params["b"])
	}
	if _, ok := params["a"]; ok {
		t.Fatal("params[a] changed, want only the declined action")
	}
}

func TestFeedbackWithoutRewardKeepsParamsButIsTraced(t *testing.T) {
	s := NewMemory()
	savedDecision(t, s, "decision-1")

	_, err := s.ApplyFeedback(contracts.FeedbackRequest{
		DecisionID: "decision-1",
		Response:   contracts.ResponseExpired,
	}, testTime)
	if err != nil {
		t.Fatalf("feedback: %v", err)
	}

	params, err := s.Params("demo-alex", testContextKey)
	if err != nil {
		t.Fatalf("params: %v", err)
	}
	if len(params) != 0 {
		t.Fatalf("params = %v, want no change for expired feedback", params)
	}
	rec := s.decisions["decision-1"]
	if rec.response.Trace.Feedback == nil || rec.response.Trace.Feedback.Response != contracts.ResponseExpired {
		t.Fatalf("trace feedback = %+v, want expired", rec.response.Trace.Feedback)
	}
	if rec.response.Trace.BetaAfter != nil {
		t.Fatalf("beta_after = %v, want absent when nothing changed", rec.response.Trace.BetaAfter)
	}
}

func TestFeedbackFillsBetaAfterForAllCandidates(t *testing.T) {
	s := NewMemory()
	savedDecision(t, s, "decision-1")

	_, err := s.ApplyFeedback(contracts.FeedbackRequest{
		DecisionID:       "decision-1",
		Response:         contracts.ResponseCompleted,
		SelectedActionID: "a",
	}, testTime)
	if err != nil {
		t.Fatalf("feedback: %v", err)
	}

	after := s.decisions["decision-1"].response.Trace.BetaAfter
	if len(after) != 5 {
		t.Fatalf("beta_after has %d entries, want 5", len(after))
	}
	if after["a"] != (contracts.BetaParams{Alpha: 2, Beta: 1}) || after["e"] != bandit.PriorParams() {
		t.Fatalf("beta_after = %+v", after)
	}
}

func TestFeedbackOnUnknownDecisionIsNotFound(t *testing.T) {
	s := NewMemory()

	_, err := s.ApplyFeedback(contracts.FeedbackRequest{
		DecisionID: "missing",
		Response:   contracts.ResponseCompleted,
	}, testTime)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestSecondFeedbackIsRejected(t *testing.T) {
	s := NewMemory()
	savedDecision(t, s, "decision-1")
	req := contracts.FeedbackRequest{
		DecisionID:       "decision-1",
		Response:         contracts.ResponseCompleted,
		SelectedActionID: "a",
	}
	if _, err := s.ApplyFeedback(req, testTime); err != nil {
		t.Fatalf("first feedback: %v", err)
	}

	_, err := s.ApplyFeedback(req, testTime)
	if !errors.Is(err, ErrFeedbackRecorded) {
		t.Fatalf("second feedback: err = %v, want ErrFeedbackRecorded", err)
	}
	params, _ := s.Params("demo-alex", testContextKey)
	if params["a"].Alpha != 2 {
		t.Fatalf("alpha = %v after rejected second feedback, want 2", params["a"].Alpha)
	}
}

func TestFeedbackOnNotPresentedActionIsRejected(t *testing.T) {
	s := NewMemory()
	savedDecision(t, s, "decision-1")

	_, err := s.ApplyFeedback(contracts.FeedbackRequest{
		DecisionID:       "decision-1",
		Response:         contracts.ResponseCompleted,
		SelectedActionID: "c",
	}, testTime)
	if !errors.Is(err, ErrInvalidFeedback) {
		t.Fatalf("err = %v, want ErrInvalidFeedback", err)
	}
	if s.decisions["decision-1"].response.Trace.Feedback != nil {
		t.Fatal("rejected feedback was stored in the trace")
	}
}

func TestUnknownResponseIsRejected(t *testing.T) {
	s := NewMemory()
	savedDecision(t, s, "decision-1")

	_, err := s.ApplyFeedback(contracts.FeedbackRequest{
		DecisionID:       "decision-1",
		Response:         contracts.ResponseType("liked"),
		SelectedActionID: "a",
	}, testTime)
	if !errors.Is(err, ErrInvalidFeedback) {
		t.Fatalf("err = %v, want ErrInvalidFeedback", err)
	}
}

func TestParamsReturnsCopy(t *testing.T) {
	s := NewMemory()
	savedDecision(t, s, "decision-1")
	if _, err := s.ApplyFeedback(contracts.FeedbackRequest{
		DecisionID:       "decision-1",
		Response:         contracts.ResponseCompleted,
		SelectedActionID: "a",
	}, testTime); err != nil {
		t.Fatalf("feedback: %v", err)
	}

	got, _ := s.Params("demo-alex", testContextKey)
	got["a"] = contracts.BetaParams{Alpha: 99, Beta: 99}

	again, _ := s.Params("demo-alex", testContextKey)
	if again["a"].Alpha != 2 {
		t.Fatalf("store changed through returned map: %+v", again["a"])
	}
}

func TestConcurrentFeedbackCountsEveryEvent(t *testing.T) {
	const n = 50
	s := NewMemory()
	for i := range n {
		savedDecision(t, s, decisionID(i))
	}

	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := s.ApplyFeedback(contracts.FeedbackRequest{
				DecisionID:       decisionID(i),
				Response:         contracts.ResponseCompleted,
				SelectedActionID: "a",
			}, testTime)
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent feedback: %v", err)
		}
	}

	params, _ := s.Params("demo-alex", testContextKey)
	if params["a"].Alpha != 1+n {
		t.Fatalf("alpha = %v, want %d", params["a"].Alpha, 1+n)
	}
}

func decisionID(i int) string {
	return fmt.Sprintf("decision-%d", i)
}
