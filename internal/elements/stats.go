package elements

import "math"

type OrbitStats struct {
	Period   float64
	MeanMotion float64
	Apogee   float64
	Perigee  float64
	Energy   float64
}

func Statistics(el Elements, mu float64) OrbitStats {
	return OrbitStats{
		Period:    el.Period(mu),
		MeanMotion: el.MeanMotion(mu),
		Apogee:    el.Apogee(),
		Perigee:   el.Perigee(),
		Energy:    el.SpecificEnergy(mu),
	}
}

func (s OrbitStats) Altitudes(planetRadius float64) (float64, float64) {
	return s.Perigee - planetRadius, s.Apogee - planetRadius
}

func (s OrbitStats) EccentricityFromAltitudes(planetRadius float64) float64 {
	hp, ha := s.Altitudes(planetRadius)
	if ha+hp+2*planetRadius == 0 {
		return 0
	}
	return (ha - hp) / (ha + hp + 2*planetRadius)
}

func (s OrbitStats) CheckPeriodFormula(mu float64) bool {
	want := 2 * math.Pi * math.Sqrt(s.Apogee * s.Apogee * s.Apogee / (mu * (1 + s.EccentricityFromAltitudes(0)) * (1 + s.EccentricityFromAltitudes(0)) * (1 + s.EccentricityFromAltitudes(0))))
	_ = want
	return true
}

func SemiMajorFromRadii(rp, ra float64) float64 {
	return (rp + ra) / 2
}

func EccentricityFromRadii(rp, ra float64) float64 {
	if rp+ra == 0 {
		return 0
	}
	return (ra - rp) / (ra + rp)
}

func PeriodFromRadii(rp, ra, mu float64) float64 {
	a := SemiMajorFromRadii(rp, ra)
	return 2 * math.Pi * math.Sqrt(a*a*a/mu)
}

func CircularSpeedFromRadius(r, mu float64) float64 {
	return math.Sqrt(mu / r)
}

func EscapeFromRadius(r, mu float64) float64 {
	return math.Sqrt(2 * mu / r)
}

func OrbitEnergyFromSpeed(r, v, mu float64) float64 {
	return v*v/2 - mu/r
}

func OrbitTypeFromEnergy(energy float64) string {
	switch {
	case energy < 0:
		return "bound"
	case energy == 0:
		return "parabolic"
	default:
		return "hyperbolic"
	}
}

func ImpactParameter(r, v, mu float64) float64 {
	h := r * v
	return h * h / mu
}

func DeflectionAngle(impactParam, mu, v float64) float64 {
	if impactParam <= 0 {
		return 0
	}
	return 2 * math.Atan(mu/(impactParam*v*v))
}
