package elements

import (
	"errors"
	"math"
)

var (
	ErrEccentricityRange  = errors.New("elements: eccentricity must satisfy 0 <= e < 1")
	ErrNegativeSemiMajor  = errors.New("elements: semi-major axis must be positive")
	ErrOrbitTypeUnsupported = errors.New("elements: orbit type not supported (elliptic only)")
)

type Elements struct {
	A    float64
	E    float64
	I    float64
	Omega float64
	W    float64
	Nu   float64
}

func New(a, e, i, omega, w, nu float64) (Elements, error) {
	if a <= 0 {
		return Elements{}, ErrNegativeSemiMajor
	}
	if e < 0 || e >= 1 {
		if e >= 1 {
			return Elements{}, ErrOrbitTypeUnsupported
		}
		return Elements{}, ErrEccentricityRange
	}
	return Elements{A: a, E: e, I: i, Omega: omega, W: w, Nu: nu}, nil
}

func (el Elements) Validate() error {
	if el.A <= 0 {
		return ErrNegativeSemiMajor
	}
	if el.E < 0 || el.E >= 1 {
		return ErrOrbitTypeUnsupported
	}
	return nil
}

func (el Elements) SemiLatusRectum() float64 {
	return el.A * (1 - el.E*el.E)
}

func (el Elements) RadiusAtNu() float64 {
	den := 1 + el.E*math.Cos(el.Nu)
	if den <= 0 {
		return math.Inf(1)
	}
	return el.SemiLatusRectum() / den
}

func (el Elements) RadiusAtNuAt(nu float64) float64 {
	den := 1 + el.E*math.Cos(nu)
	if den <= 0 {
		return math.Inf(1)
	}
	return el.SemiLatusRectum() / den
}

func (el Elements) Period(mu float64) float64 {
	if mu <= 0 {
		return 0
	}
	return 2 * math.Pi * math.Sqrt(el.A*el.A*el.A/mu)
}

func (el Elements) MeanMotion(mu float64) float64 {
	if mu <= 0 {
		return 0
	}
	return math.Sqrt(mu / (el.A * el.A * el.A))
}

func (el Elements) SpecificEnergy(mu float64) float64 {
	return -mu / (2 * el.A)
}

func (el Elements) Apogee() float64 {
	return el.A * (1 + el.E)
}

func (el Elements) Perigee() float64 {
	return el.A * (1 - el.E)
}

func (el Elements) EccentricAnomalyFromMean(m float64) (float64, error) {
	if el.E >= 1 || el.E < 0 {
		return 0, ErrEccentricityRange
	}
	return SolveKepler(m, el.E)
}

func (el Elements) TrueAnomalyFromMean(m float64) (float64, error) {
	ecc, err := el.EccentricAnomalyFromMean(m)
	if err != nil {
		return 0, err
	}
	return TrueFromEccentric(ecc, el.E), nil
}

func NormalizeMean(m float64) float64 {
	twoPi := 2 * math.Pi
	m = math.Mod(m, twoPi)
	if m < 0 {
		m += twoPi
	}
	if m > math.Pi {
		m -= twoPi
	}
	return m
}

func SolveKepler(m, e float64) (float64, error) {
	if e < 0 || e >= 1 {
		return 0, ErrEccentricityRange
	}
	m = NormalizeMean(m)
	E := m
	if e > 0.8 {
		E = math.Pi
	} else {
		E = m + e*math.Sin(m)
	}
	for i := 0; i < 200; i++ {
		f := E - e*math.Sin(E) - m
		df := 1 - e*math.Cos(E)
		if math.Abs(f) < 1e-14 {
			return E, nil
		}
		if df == 0 {
			df = 1e-12
		}
		delta := f / df
		E -= delta
		if math.Abs(delta) < 1e-15 {
			return E, nil
		}
	}
	return 0, errors.New("elements: kepler iteration did not converge")
}

func TrueFromEccentric(E, e float64) float64 {
	nu := 2 * math.Atan2(math.Sqrt(1+e)*math.Sin(E/2), math.Sqrt(1-e)*math.Cos(E/2))
	return nu
}

func EccentricFromTrue(nu, e float64) float64 {
	E := 2 * math.Atan2(math.Sqrt(1-e)*math.Sin(nu/2), math.Sqrt(1+e)*math.Cos(nu/2))
	return E
}

func MeanFromEccentric(E, e float64) float64 {
	return E - e*math.Sin(E)
}

func ArgumentOfLatitude(el Elements) float64 {
	return el.W + el.Nu
}
