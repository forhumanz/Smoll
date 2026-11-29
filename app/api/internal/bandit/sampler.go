// Package bandit implements the Thompson Sampling step of the decision
// pipeline (Phase 1, T1.6). Each candidate's success rate is drawn from its
// Beta(alpha, beta) distribution; candidates are ranked by their draws.
// The standard library has no Beta sampler, so Beta is built from Gamma draws.
package bandit

import (
	"cmp"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/forhumanz/smoll/app/api/internal/contracts"
)

// Candidate is one admissible action with the Beta parameters of its
// (user, context_key, action) entry.
type Candidate struct {
	ActionID string
	// Category is the primary category of the action, used by the diversity
	// rule of SelectPresented. Empty means unknown: it never conflicts.
	Category string
	Params   contracts.BetaParams
}

// Draw is the Thompson sample of one candidate.
type Draw struct {
	ActionID string
	Category string
	Theta    float64
}

// Sampler draws from Beta distributions. Inject a seeded *rand.Rand to make
// draws reproducible in tests.
type Sampler struct {
	rng *rand.Rand
}

// NewSampler returns a Sampler that draws from rng.
func NewSampler(rng *rand.Rand) *Sampler {
	return &Sampler{rng: rng}
}

// SampleBeta returns one draw from Beta(alpha, beta). Both parameters must be
// finite and greater than zero.
func (s *Sampler) SampleBeta(alpha, beta float64) (float64, error) {
	if !validParam(alpha) || !validParam(beta) {
		return 0, fmt.Errorf("beta parameters must be finite and > 0, got alpha=%v beta=%v", alpha, beta)
	}
	for {
		x := s.gamma(alpha)
		y := s.gamma(beta)
		// Both gamma draws can underflow to zero for very small shapes; retry then.
		if x+y > 0 {
			return x / (x + y), nil
		}
	}
}

// ThompsonDraws draws one theta per candidate and returns the draws sorted from
// highest to lowest. Equal draws keep the input order.
func (s *Sampler) ThompsonDraws(candidates []Candidate) ([]Draw, error) {
	draws := make([]Draw, 0, len(candidates))
	for _, c := range candidates {
		theta, err := s.SampleBeta(c.Params.Alpha, c.Params.Beta)
		if err != nil {
			return nil, fmt.Errorf("sample %s: %w", c.ActionID, err)
		}
		draws = append(draws, Draw{ActionID: c.ActionID, Category: c.Category, Theta: theta})
	}
	slices.SortStableFunc(draws, func(a, b Draw) int {
		return cmp.Compare(b.Theta, a.Theta)
	})
	return draws, nil
}

func validParam(v float64) bool {
	return v > 0 && !math.IsInf(v, 1)
}

// gamma draws from Gamma(shape, 1) using the Marsaglia-Tsang method. Shapes
// below 1 use the boost Gamma(shape) = Gamma(shape+1) * U^(1/shape).
func (s *Sampler) gamma(shape float64) float64 {
	if shape < 1 {
		return s.gamma(shape+1) * math.Pow(s.rng.Float64(), 1/shape)
	}
	d := shape - 1.0/3.0
	c := 1 / math.Sqrt(9*d)
	for {
		x := s.rng.NormFloat64()
		v := 1 + c*x
		if v <= 0 {
			continue
		}
		v = v * v * v
		u := s.rng.Float64()
		if u < 1-0.0331*x*x*x*x {
			return d * v
		}
		if math.Log(u) < 0.5*x*x+d*(1-v+math.Log(v)) {
			return d * v
		}
	}
}
