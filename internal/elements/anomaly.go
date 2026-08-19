package elements

import "math"

type AnomalySet struct {
	M  float64
	E  float64
	Nu float64
}

func Anomalies(el Elements, m float64) (AnomalySet, error) {
	mm := NormalizeMean(m)
	E, err := SolveKepler(mm, el.E)
	if err != nil {
		return AnomalySet{}, err
	}
	nu := TrueFromEccentric(E, el.E)
	return AnomalySet{M: mm, E: E, Nu: nu}, nil
}

func AnomaliesFromEccentric(el Elements, E float64) AnomalySet {
	return AnomalySet{
		M:  MeanFromEccentric(E, el.E),
		E:  E,
		Nu: TrueFromEccentric(E, el.E),
	}
}

func AnomaliesFromTrue(el Elements, nu float64) AnomalySet {
	E := EccentricFromTrue(nu, el.E)
	return AnomalySet{
		M:  MeanFromEccentric(E, el.E),
		E:  E,
		Nu: nu,
	}
}

func EccentricAt(el Elements, m float64) (float64, error) {
	return SolveKepler(m, el.E)
}

func MeanMotionDeg(mu, a float64) float64 {
	if a <= 0 {
		return 0
	}
	return math.Sqrt(mu/(a*a*a)) * 180 / math.Pi
}

func TimeSincePerigee(m, mu, a float64) float64 {
	n := math.Sqrt(mu / (a * a * a))
	if n <= 0 {
		return 0
	}
	return m / n
}

func MeanAnomalyAtTime(t, mu, a float64) float64 {
	n := math.Sqrt(mu / (a * a * a))
	return n * t
}

func RadialVelocity(el Elements, E float64) float64 {
	num := el.E * math.Sin(E)
	den := 1 - el.E*math.Cos(E)
	if den == 0 {
		return 0
	}
	return num / den
}

func FlightPathAngle(el Elements, E float64) float64 {
	if el.E == 0 {
		return 0
	}
	num := el.E * math.Sin(E)
	den := math.Sqrt(1 - el.E*el.E)
	if den == 0 {
		return 0
	}
	return math.Atan(num / den)
}

func DeltaV(el, target Elements, mu float64) float64 {
	return math.Sqrt(mu/el.A)*math.Sqrt(2/target.Perigee()-1/el.A) -
		math.Sqrt(mu/target.A)
}

func SameOrbitPlane(a, b Elements) bool {
	return math.Abs(a.I-b.I) < 1e-9 && math.Abs(a.Omega-b.Omega) < 1e-9
}
