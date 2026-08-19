package orbit

import (
	"math"

	"kepler-2body/internal/elements"
	"kepler-2body/internal/state"
)

type Comparison struct {
	ELong   float64
	EAngle  float64
	PosDiff float64
	VelDiff float64
}

func CompareStates(a, b state.State) Comparison {
	posDiff := math.Hypot(math.Hypot(a.R.X-b.R.X, a.R.Y-b.R.Y), a.R.Z-b.R.Z)
	velDiff := math.Hypot(math.Hypot(a.V.X-b.V.X, a.V.Y-b.V.Y), a.V.Z-b.V.Z)
	return Comparison{PosDiff: posDiff, VelDiff: velDiff}
}

func ElementsEqual(a, b elements.Elements, tol float64) bool {
	return math.Abs(a.A-b.A) < tol*math.Max(a.A, 1) &&
		math.Abs(a.E-b.E) < tol &&
		angDiff(a.I, b.I) < tol &&
		angDiff(a.Omega, b.Omega) < tol &&
		angDiff(a.W, b.W) < tol
}

func angDiff(a, b float64) float64 {
	d := math.Abs(a - b)
	for d > math.Pi {
		d -= 2 * math.Pi
	}
	return math.Abs(d)
}

func StateFromMean(el elements.Elements, m, mu float64) (state.State, error) {
	an, err := elements.Anomalies(el, m)
	if err != nil {
		return state.State{}, err
	}
	work := el
	work.Nu = an.Nu
	return state.FromElements(work, mu)
}

func SemiMajorFromState(st state.State, mu float64) (float64, error) {
	a := st.SemiMajor(mu)
	if math.IsInf(a, 1) {
		return 0, elements.ErrOrbitTypeUnsupported
	}
	return a, nil
}

func CheckVisVivaA(st state.State, a, mu float64) bool {
	lhs := st.NormV()*st.NormV()/2 - mu/st.NormR()
	rhs := -mu / (2 * a)
	return math.Abs(lhs-rhs) < 1e-9*math.Max(math.Abs(rhs), 1)
}

func PeriodFromSMA(a, mu float64) float64 {
	return 2 * math.Pi * math.Sqrt(a*a*a/mu)
}

func SMAFromPeriod(period, mu float64) float64 {
	return math.Cbrt(mu * period * period / (4 * math.Pi * math.Pi))
}

func EccentricityFromRV(st state.State, mu float64) float64 {
	return st.Eccentricity(mu)
}

func TrueAnomalyFromRV(st state.State, mu float64) (float64, error) {
	el, err := state.FromState(st, mu)
	if err != nil {
		return 0, err
	}
	return el.Nu, nil
}

func ArgumentOfLatitudeFromRV(st state.State, mu float64) (float64, error) {
	el, err := state.FromState(st, mu)
	if err != nil {
		return 0, err
	}
	return elements.ArgumentOfLatitude(el), nil
}

func EccentricAnomalyFromRV(st state.State, mu float64) (float64, error) {
	el, err := state.FromState(st, mu)
	if err != nil {
		return 0, err
	}
	return elements.EccentricFromTrue(el.Nu, el.E), nil
}

func MeanAnomalyFromRV(st state.State, mu float64) (float64, error) {
	el, err := state.FromState(st, mu)
	if err != nil {
		return 0, err
	}
	E := elements.EccentricFromTrue(el.Nu, el.E)
	return elements.MeanFromEccentric(E, el.E), nil
}

func FlightPathAngleFromRV(st state.State, mu float64) (float64, error) {
	el, err := state.FromState(st, mu)
	if err != nil {
		return 0, err
	}
	return elements.FlightPathAngle(el, elements.EccentricFromTrue(el.Nu, el.E)), nil
}

func RadiusFromRV(st state.State) float64 {
	return st.NormR()
}
