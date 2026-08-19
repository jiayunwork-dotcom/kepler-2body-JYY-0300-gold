package orbit

import (
	"math"

	"kepler-2body/internal/elements"
)

type Maneuver struct {
	Type     string
	DeltaV   float64
	Duration float64
}

func PlaneChangeDeltaV(v, inc1, inc2 float64) float64 {
	return 2 * v * math.Abs(math.Sin((inc2-inc1)/2))
}

func OrbitRaiseDeltaV(r1, r2, mu float64) float64 {
	return HohmannDeltaV(r1, r2, mu)
}

func CircularizeDeltaV(r, mu, e float64) float64 {
	if r <= 0 {
		return 0
	}
	vEllipse := math.Sqrt(mu / r * (2 - (1-e)/(1+e)))
	vCirc := math.Sqrt(mu / r)
	return math.Abs(vEllipse - vCirc)
}

func BiEllipticDeltaV(r1, r2, rb, mu float64) float64 {
	if rb <= r1 || rb <= r2 {
		return math.Inf(1)
	}
	dv1 := math.Abs(math.Sqrt(mu/r1*(2-r1/((r1+rb)/2))) - math.Sqrt(mu/r1))
	dv2 := math.Abs(math.Sqrt(mu/r2*(2-r2/((r2+rb)/2))) - math.Sqrt(mu/r2))
	dvM := math.Abs(math.Sqrt(mu/rb*(2-rb/((r1+rb)/2))) - math.Sqrt(mu/rb*(2-rb/((r2+rb)/2))))
	return dv1 + dvM + dv2
}

func FuelMass(deltaV, isp, g0, initialMass float64) float64 {
	ve := isp * g0
	if ve <= 0 {
		return 0
	}
	return initialMass * (1 - math.Exp(-deltaV/ve))
}

func TimeToApogee(el elements.Elements, mu float64) float64 {
	if el.E <= 0 {
		return el.Period(mu) / 2
	}
	E := math.Acos(-el.E)
	M := MeanFromEccentricAt(el.E, E)
	n := el.MeanMotion(mu)
	return M / n
}

func MeanFromEccentricAt(e, E float64) float64 {
	return E - e*math.Sin(E)
}

func TrueAnomalyAtApogee(el elements.Elements) float64 {
	return math.Pi
}

func TrueAnomalyAtPerigee(el elements.Elements) float64 {
	return 0
}

func ArgumentOfPeriapsisChange(dv, v, h, mu float64) float64 {
	if v <= 0 {
		return 0
	}
	// small-angle approximation for radial impulse
	return 2 * math.Atan(dv/v) * h / (h * h / mu)
}

func SynodicPeriod(p1, p2 float64) float64 {
	if p1 <= 0 || p2 <= 0 {
		return 0
	}
	return 1 / math.Abs(1/p1-1/p2)
}

func RelativeGeometry(el1, el2 elements.Elements) float64 {
	// rough angular separation of two orbits
	return math.Abs(el1.Omega-el2.Omega) + math.Abs(el1.I-el2.I)
}
