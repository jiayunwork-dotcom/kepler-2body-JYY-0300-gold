package orbit

import (
	"math"

	"kepler-2body/internal/elements"
	"kepler-2body/internal/state"
)

type Circular struct {
	Radius float64
	Period float64
	Speed  float64
}

func CircularOrbit(r, mu float64) Circular {
	return Circular{
		Radius: r,
		Period: 2 * math.Pi * math.Sqrt(r*r*r/mu),
		Speed:  math.Sqrt(mu / r),
	}
}

func (c Circular) Elements() elements.Elements {
	el, _ := elements.New(c.Radius, 0, 0, 0, 0, 0)
	return el
}

func (c Circular) State(mu float64) state.State {
	speed := c.Speed
	return state.State{
		R: state.RVector{X: c.Radius, Y: 0, Z: 0},
		V: state.VVector{X: 0, Y: speed, Z: 0},
	}
}

func HohmannDeltaV(r1, r2, mu float64) float64 {
	if r1 <= 0 || r2 <= 0 {
		return 0
	}
	v1 := math.Sqrt(mu / r1)
	at := math.Sqrt(mu * (2/r1 - 1/((r1+r2)/2)))
	dv1 := at - v1
	v2 := math.Sqrt(mu / r2)
	at2 := math.Sqrt(mu * (2/r2 - 1/((r1+r2)/2)))
	dv2 := v2 - at2
	return math.Abs(dv1) + math.Abs(dv2)
}

func TransferTime(r1, r2, mu float64) float64 {
	aT := (r1 + r2) / 2
	return math.Pi * math.Sqrt(aT*aT*aT/mu)
}

func EscapeSpeed(r, mu float64) float64 {
	return math.Sqrt(2 * mu / r)
}

func CircularSpeed(r, mu float64) float64 {
	return math.Sqrt(mu / r)
}

func IsBound(energy float64) bool {
	return energy < 0
}

func IsCircular(e float64) bool {
	return math.Abs(e) < 1e-12
}

func RadialSpeed(r, mu, a, e float64) float64 {
	if r <= 0 {
		return 0
	}
	return math.Sqrt(mu/a * (e*e - 1 + 2*a/r))
}

func SemiLatusFromRV(st state.State, mu float64) float64 {
	h := st.AngularMomentum().Norm()
	return h * h / mu
}

func ParameterFromElements(el elements.Elements) float64 {
	return el.SemiLatusRectum()
}

func DeltaEnergy(a1, a2, mu float64) float64 {
	return -mu/(2*a2) + mu/(2*a1)
}

func Altitude(r, planetRadius float64) float64 {
	return r - planetRadius
}

func PeriodAtAltitude(altitude, planetRadius, mu float64) float64 {
	return 2 * math.Pi * math.Sqrt((altitude+planetRadius)*(altitude+planetRadius)*(altitude+planetRadius)/mu)
}
