package orbit

import (
	"math"

	"kepler-2body/internal/elements"
	"kepler-2body/internal/state"
)

type Result struct {
	Elements   elements.Elements
	Anomalies  elements.AnomalySet
	State      state.State
	Period     float64
	Energy     float64
	MeanMotion float64
}

func Propagate(el elements.Elements, m float64, mu float64) (Result, error) {
	if err := el.Validate(); err != nil {
		return Result{}, err
	}
	an, err := elements.Anomalies(el, m)
	if err != nil {
		return Result{}, err
	}
	work := el
	work.Nu = an.Nu
	st, err := bindState(work, mu)
	if err != nil {
		return Result{}, err
	}
	return Result{
		Elements:   work,
		Anomalies:  an,
		State:      st,
		Period:     el.Period(mu),
		Energy:     el.SpecificEnergy(mu),
		MeanMotion: el.MeanMotion(mu),
	}, nil
}

func PropagateState(st state.State, mu float64) (Result, error) {
	el, err := state.FromState(st, mu)
	if err != nil {
		return Result{}, err
	}
	return Propagate(el, 0, mu)
}

func RadiusMatches(el elements.Elements, st state.State) bool {
	rFromNu := el.RadiusAtNu()
	rFromState := st.NormR()
	return relErr(rFromNu, rFromState) < 1e-9
}

func VivisCheck(st state.State, mu float64) bool {
	lhs := st.NormV()*st.NormV()/2 - mu/st.NormR()
	rhs := st.SpecificEnergy(mu)
	return relErr(lhs, rhs) < 1e-12
}

func EnergyMatchesSemiMajor(st state.State, mu float64) bool {
	a := st.SemiMajor(mu)
	if math.IsInf(a, 1) {
		return false
	}
	energy := st.SpecificEnergy(mu)
	want := -mu / (2 * a)
	return relErr(energy, want) < 1e-12
}

func AngularMomentumMatches(el elements.Elements, st state.State, mu float64) bool {
	h := st.AngularMomentum().Norm()
	p := el.SemiLatusRectum()
	want := math.Sqrt(mu * p)
	return relErr(h, want) < 1e-9
}

func relErr(a, b float64) float64 {
	den := math.Max(math.Abs(a), math.Abs(b))
	if den == 0 {
		return 0
	}
	return math.Abs(a-b) / den
}

func RoundTripError(el elements.Elements, mu float64) float64 {
	st, err := state.FromElements(el, mu)
	if err != nil {
		return math.Inf(1)
	}
	back, err := state.FromState(st, mu)
	if err != nil {
		return math.Inf(1)
	}
	return maxRel(el, back)
}

func maxRel(a, b elements.Elements) float64 {
	return math.Max(math.Max(math.Abs(a.A-b.A), math.Abs(a.E-b.E)),
		math.Max(angleDiff(a.I, b.I), math.Max(angleDiff(a.Omega, b.Omega), angleDiff(a.W, b.W))))
}

func angleDiff(a, b float64) float64 {
	d := math.Abs(a - b)
	for d > math.Pi {
		d -= 2 * math.Pi
	}
	return math.Abs(d)
}
