package bandit

import "testing"

func TestSelectPresentedReturnsTwoHighestDraws(t *testing.T) {
	draws := []Draw{
		{ActionID: "a", Theta: 0.9},
		{ActionID: "b", Theta: 0.7},
		{ActionID: "c", Theta: 0.5},
		{ActionID: "d", Theta: 0.1},
	}

	got, err := SelectPresented(draws)
	if err != nil {
		t.Fatalf("SelectPresented() unexpected error: %v", err)
	}
	if len(got) != 2 || got[0].ActionID != "a" || got[1].ActionID != "b" {
		t.Errorf("SelectPresented() = %+v, want a then b", got)
	}
}

func TestSelectPresentedSkipsRepeatedActionIDs(t *testing.T) {
	draws := []Draw{
		{ActionID: "a", Theta: 0.9},
		{ActionID: "a", Theta: 0.8},
		{ActionID: "b", Theta: 0.4},
		{ActionID: "c", Theta: 0.3},
	}

	got, err := SelectPresented(draws)
	if err != nil {
		t.Fatalf("SelectPresented() unexpected error: %v", err)
	}
	if len(got) != 2 || got[0].ActionID != "a" || got[1].ActionID != "b" {
		t.Errorf("SelectPresented() = %+v, want distinct a then b", got)
	}
}

func TestSelectPresentedErrorsWithFewerThanTwoDistinctActions(t *testing.T) {
	tests := []struct {
		name  string
		draws []Draw
	}{
		{name: "no draws", draws: nil},
		{name: "one action", draws: []Draw{{ActionID: "a", Theta: 0.5}}},
		{name: "one action repeated", draws: []Draw{{ActionID: "a", Theta: 0.5}, {ActionID: "a", Theta: 0.4}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := SelectPresented(tt.draws); err == nil {
				t.Error("SelectPresented() error = nil, want error")
			}
		})
	}
}
