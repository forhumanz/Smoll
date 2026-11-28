package bandit

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/forhumanz/smoll/backend/internal/contracts"
)

func newTestSampler(seed uint64) *Sampler {
	return NewSampler(rand.New(rand.NewPCG(seed, 0x5eed)))
}

func TestSampleBetaStaysInUnitInterval(t *testing.T) {
	s := newTestSampler(1)
	for _, p := range [][2]float64{{0.5, 0.5}, {1, 1}, {2, 5}, {50, 3}} {
		for i := 0; i < 10000; i++ {
			x, err := s.SampleBeta(p[0], p[1])
			if err != nil {
				t.Fatalf("SampleBeta(%v, %v) unexpected error: %v", p[0], p[1], err)
			}
			if !(x >= 0 && x <= 1) {
				t.Fatalf("SampleBeta(%v, %v) = %v, outside [0, 1]", p[0], p[1], x)
			}
		}
	}
}

func TestSampleBetaMeanMatchesDistribution(t *testing.T) {
	tests := []struct {
		alpha, beta float64
	}{
		{1, 1},
		{2, 5},
		{0.5, 0.5},
	}
	const draws = 200000
	const tolerance = 0.005

	for _, tt := range tests {
		s := newTestSampler(42)
		var sum float64
		for i := 0; i < draws; i++ {
			x, err := s.SampleBeta(tt.alpha, tt.beta)
			if err != nil {
				t.Fatalf("SampleBeta(%v, %v) unexpected error: %v", tt.alpha, tt.beta, err)
			}
			sum += x
		}
		want := tt.alpha / (tt.alpha + tt.beta)
		if got := sum / draws; math.Abs(got-want) > tolerance {
			t.Errorf("Beta(%v, %v) mean = %.4f, want %.4f ± %.3f", tt.alpha, tt.beta, got, want, tolerance)
		}
	}
}

func TestSampleBetaRejectsInvalidParameters(t *testing.T) {
	invalid := []struct {
		name        string
		alpha, beta float64
	}{
		{"zero alpha", 0, 1},
		{"negative beta", 1, -1},
		{"NaN alpha", math.NaN(), 1},
		{"infinite beta", 1, math.Inf(1)},
	}
	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := newTestSampler(1).SampleBeta(tt.alpha, tt.beta); err == nil {
				t.Errorf("SampleBeta(%v, %v) error = nil, want error", tt.alpha, tt.beta)
			}
		})
	}
}

func TestThompsonDrawsSortedDescending(t *testing.T) {
	candidates := []Candidate{
		{ActionID: "a", Params: contracts.BetaParams{Alpha: 1, Beta: 1}},
		{ActionID: "b", Params: contracts.BetaParams{Alpha: 3, Beta: 1}},
		{ActionID: "c", Params: contracts.BetaParams{Alpha: 1, Beta: 4}},
		{ActionID: "d", Params: contracts.BetaParams{Alpha: 2, Beta: 2}},
		{ActionID: "e", Params: contracts.BetaParams{Alpha: 1, Beta: 1}},
	}

	draws, err := newTestSampler(7).ThompsonDraws(candidates)
	if err != nil {
		t.Fatalf("ThompsonDraws() unexpected error: %v", err)
	}
	if len(draws) != len(candidates) {
		t.Fatalf("len(draws) = %d, want %d", len(draws), len(candidates))
	}
	seen := map[string]bool{}
	for i, d := range draws {
		seen[d.ActionID] = true
		if i > 0 && draws[i-1].Theta < d.Theta {
			t.Errorf("draws not sorted descending at %d: %v then %v", i, draws[i-1].Theta, d.Theta)
		}
	}
	if len(seen) != len(candidates) {
		t.Errorf("draws contain %d distinct actions, want %d", len(seen), len(candidates))
	}
}

func TestThompsonDrawsFavoursHigherPosterior(t *testing.T) {
	strong := Candidate{ActionID: "strong", Params: contracts.BetaParams{Alpha: 1000, Beta: 1}}
	weak := Candidate{ActionID: "weak", Params: contracts.BetaParams{Alpha: 1, Beta: 1000}}

	s := newTestSampler(3)
	for i := 0; i < 200; i++ {
		draws, err := s.ThompsonDraws([]Candidate{weak, strong})
		if err != nil {
			t.Fatalf("ThompsonDraws() unexpected error: %v", err)
		}
		if draws[0].ActionID != "strong" {
			t.Fatalf("iteration %d: top draw = %s, want strong", i, draws[0].ActionID)
		}
	}
}

func TestThompsonDrawsIsReproducibleWithSameSeed(t *testing.T) {
	candidates := []Candidate{
		{ActionID: "a", Params: contracts.BetaParams{Alpha: 2, Beta: 3}},
		{ActionID: "b", Params: contracts.BetaParams{Alpha: 4, Beta: 1}},
		{ActionID: "c", Params: contracts.BetaParams{Alpha: 1, Beta: 1}},
	}

	first, err := newTestSampler(99).ThompsonDraws(candidates)
	if err != nil {
		t.Fatalf("ThompsonDraws() unexpected error: %v", err)
	}
	second, err := newTestSampler(99).ThompsonDraws(candidates)
	if err != nil {
		t.Fatalf("ThompsonDraws() unexpected error: %v", err)
	}
	for i := range first {
		if first[i] != second[i] {
			t.Errorf("draw %d differs between identical seeds: %+v vs %+v", i, first[i], second[i])
		}
	}
}

func TestThompsonDrawsPropagatesInvalidParameters(t *testing.T) {
	candidates := []Candidate{
		{ActionID: "ok", Params: contracts.BetaParams{Alpha: 1, Beta: 1}},
		{ActionID: "bad", Params: contracts.BetaParams{Alpha: 0, Beta: 1}},
	}

	if _, err := newTestSampler(1).ThompsonDraws(candidates); err == nil {
		t.Error("ThompsonDraws() error = nil, want error for candidate with alpha=0")
	}
}
