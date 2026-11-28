package store

import (
	"testing"
	"time"

	"github.com/forhumanz/smoll/backend/internal/bandit"
	"github.com/forhumanz/smoll/backend/internal/contracts"
)

// saveFor stores a decision of userID created at createdAt, with the same
// candidate set as savedDecision.
func saveFor(t *testing.T, s *Memory, userID, id string, createdAt time.Time) {
	t.Helper()
	candidates := []string{"a", "b", "c", "d", "e"}
	before := make(map[string]contracts.BetaParams, len(candidates))
	for _, c := range candidates {
		before[c] = bandit.PriorParams()
	}
	err := s.SaveDecision(userID, contracts.DecisionResponse{
		DecisionID: id,
		Trace: contracts.DecisionTrace{
			ContextKey:   testContextKey,
			CandidateIDs: candidates,
			ValidatedIDs: candidates,
			BetaBefore:   before,
			SelectedIDs:  []string{"a", "b"},
		},
	}, createdAt)
	if err != nil {
		t.Fatalf("save decision %q: %v", id, err)
	}
}

func TestHistoryIsScopedToUserAndNewestFirst(t *testing.T) {
	s := NewMemory()
	saveFor(t, s, "demo-alex", "old", testTime)
	saveFor(t, s, "demo-alex", "newest", testTime.Add(2*time.Hour))
	saveFor(t, s, "demo-alex", "middle", testTime.Add(time.Hour))
	saveFor(t, s, "someone-else", "other", testTime.Add(3*time.Hour))

	got, err := s.History("demo-alex")
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	var ids []string
	for _, d := range got {
		ids = append(ids, d.DecisionID)
	}
	if want := []string{"newest", "middle", "old"}; !equalStrings(ids, want) {
		t.Fatalf("history ids = %v, want %v", ids, want)
	}
	if got[0].ContextKey != testContextKey || got[0].Trace.ContextKey != testContextKey {
		t.Fatalf("summary = %+v, want the context key", got[0])
	}
}

func TestHistoryIsEmptyNotNilForUnknownUser(t *testing.T) {
	got, err := NewMemory().History("nobody")
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	if got == nil || len(got) != 0 {
		t.Fatalf("history = %v, want an empty non-nil slice", got)
	}
}

func TestHistoryShowsFeedbackInTrace(t *testing.T) {
	s := NewMemory()
	saveFor(t, s, "demo-alex", "decision-1", testTime)
	if _, err := s.ApplyFeedback(contracts.FeedbackRequest{
		DecisionID:       "decision-1",
		Response:         contracts.ResponseCompleted,
		SelectedActionID: "a",
	}, testTime); err != nil {
		t.Fatalf("feedback: %v", err)
	}

	got, _ := s.History("demo-alex")
	trace := got[0].Trace
	if trace.Feedback == nil || trace.Feedback.Response != contracts.ResponseCompleted {
		t.Fatalf("trace feedback = %+v, want completed", trace.Feedback)
	}
	if trace.BetaAfter["a"].Alpha != 2 {
		t.Fatalf("beta_after[a] = %+v, want alpha 2", trace.BetaAfter["a"])
	}
}

func TestStatsListsOnlyUsersParamsSorted(t *testing.T) {
	s := NewMemory()
	saveFor(t, s, "demo-alex", "d1", testTime)
	saveFor(t, s, "someone-else", "d2", testTime)
	if _, err := s.ApplyFeedback(contracts.FeedbackRequest{
		DecisionID:       "d1",
		Response:         contracts.ResponseDeclined,
		SelectedActionID: "b",
	}, testTime); err != nil {
		t.Fatalf("feedback: %v", err)
	}
	if _, err := s.ApplyFeedback(contracts.FeedbackRequest{
		DecisionID:       "d2",
		Response:         contracts.ResponseCompleted,
		SelectedActionID: "a",
	}, testTime); err != nil {
		t.Fatalf("feedback for other user: %v", err)
	}

	got, err := s.Stats("demo-alex")
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("stats = %+v, want only demo-alex's updated action", got)
	}
	want := contracts.ActionStats{ContextKey: testContextKey, ActionID: "b", Alpha: 1, Beta: 2}
	if got[0] != want {
		t.Fatalf("stats[0] = %+v, want %+v", got[0], want)
	}
}

func TestStatsIsEmptyNotNilForUnknownUser(t *testing.T) {
	got, err := NewMemory().Stats("nobody")
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if got == nil || len(got) != 0 {
		t.Fatalf("stats = %v, want an empty non-nil slice", got)
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestHistoryOrdersEqualTimestampsByInsertionNewestFirst(t *testing.T) {
	s := NewMemory()
	saveFor(t, s, "demo-alex", "zzz-first", testTime)
	saveFor(t, s, "demo-alex", "aaa-second", testTime)

	got, err := s.History("demo-alex")
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	if len(got) != 2 || got[0].DecisionID != "aaa-second" || got[1].DecisionID != "zzz-first" {
		t.Fatalf("history = %+v, want the later insertion first", got)
	}
}
