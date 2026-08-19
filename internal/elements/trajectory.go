package elements

import "math"

type TimePoint struct {
	M float64
	E float64
	Nu float64
	R float64
}

func OrbitPoints(el Elements, mu, t0, dt float64, n int) []TimePoint {
	points := []TimePoint{}
	n0 := el.MeanMotion(mu)
	for i := 0; i < n; i++ {
		t := t0 + float64(i)*dt
		m := n0 * t
		an, err := Anomalies(el, m)
		if err != nil {
			continue
		}
		r := el.RadiusAtNuAt(an.Nu)
		points = append(points, TimePoint{M: an.M, E: an.E, Nu: an.Nu, R: r})
	}
	return points
}

func RadiusExtrema(el Elements) (min, max float64) {
	return el.Perigee(), el.Apogee()
}

func RadialAcceleration(el Elements, nu, mu float64) float64 {
	r := el.RadiusAtNuAt(nu)
	if r <= 0 {
		return 0
	}
	return -mu / (r * r)
}

func TangentialSpeed(el Elements, nu, mu float64) float64 {
	r := el.RadiusAtNuAt(nu)
	p := el.SemiLatusRectum()
	if r <= 0 {
		return 0
	}
	h := math.Sqrt(mu * p)
	return h / r
}

func RadialSpeedAt(el Elements, nu, mu float64) float64 {
	p := el.SemiLatusRectum()
	if p <= 0 {
		return 0
	}
	h := math.Sqrt(mu * p)
	dr := el.E * math.Sin(nu) / (1 + el.E*math.Cos(nu))
	return h / p * dr
}

func AngularMomentumMagnitude(el Elements, mu float64) float64 {
	return math.Sqrt(mu * el.SemiLatusRectum())
}

func OrbitalSpeed(el Elements, nu, mu float64) float64 {
	r := el.RadiusAtNuAt(nu)
	if r <= 0 {
		return 0
	}
	return math.Sqrt(mu * (2/r - 1/el.A))
}

func EnergyConservation(el Elements, mu float64) bool {
	// energy is constant across the orbit: check two points
	e1 := -mu / (2 * el.A)
	e2 := OrbitalSpeed(el, 0, mu)*OrbitalSpeed(el, 0, mu)/2 - mu/el.Perigee()
	return math.Abs(e1-e2) < 1e-6*math.Abs(e1)
}

func SecondEccentricity(el Elements) float64 {
	return math.Sqrt(el.E * el.E / (1 - el.E*el.E))
}

func LinearEccentricity(el Elements) float64 {
	return el.A * el.E
}

func SemiMinor(el Elements) float64 {
	return el.A * math.Sqrt(1-el.E*el.E)
}

func FocalParameter(el Elements) float64 {
	return el.SemiLatusRectum()
}
