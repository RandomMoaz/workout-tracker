// Package onerm implements the STRATEGY pattern for estimating a one-rep max.
//
// Several formulas exist in strength training, each with different assumptions.
// Rather than hard-coding one, we define a Formula interface and let the rest
// of the app depend on that abstraction. Swapping formulas is a config change.
package onerm

import "math"

// Formula is the strategy interface: estimate a one-rep max from a working set.
type Formula interface {
	Name() string
	Estimate(weight float64, reps int) float64
}

// Epley: weight * (1 + reps/30). A common, slightly optimistic estimate.
type Epley struct{}

func (Epley) Name() string { return "epley" }
func (Epley) Estimate(weight float64, reps int) float64 {
	if reps <= 1 {
		return weight
	}
	return weight * (1 + float64(reps)/30)
}

// Brzycki: weight * 36 / (37 - reps). Popular and conservative at low reps.
type Brzycki struct{}

func (Brzycki) Name() string { return "brzycki" }
func (Brzycki) Estimate(weight float64, reps int) float64 {
	if reps <= 1 || reps >= 37 {
		return weight
	}
	return weight * 36 / (37 - float64(reps))
}

// Lombardi: weight * reps^0.10. Simple power-law estimate.
type Lombardi struct{}

func (Lombardi) Name() string { return "lombardi" }
func (Lombardi) Estimate(weight float64, reps int) float64 {
	if reps <= 1 {
		return weight
	}
	return weight * math.Pow(float64(reps), 0.10)
}

// FromName is a tiny FACTORY that selects a strategy by name,
// defaulting to Epley for anything unrecognized.
func FromName(name string) Formula {
	switch name {
	case "brzycki":
		return Brzycki{}
	case "lombardi":
		return Lombardi{}
	default:
		return Epley{}
	}
}
