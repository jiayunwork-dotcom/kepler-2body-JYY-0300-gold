package state

import (
	"math"

	"kepler-2body/internal/elements"
)

type PolarState struct {
	R    float64
	Theta float64
	VR   float64
	VT   float64
}

func ToPolar(s State) PolarState {
	r := s.NormR()
	theta := math.Atan2(s.R.Y, s.R.X)
	vx := s.V.X
	vy := s.V.Y
	vr := (s.R.X*vx + s.R.Y*vy) / r
	vt := (s.R.X*vy - s.R.Y*vx) / r
	return PolarState{R: r, Theta: theta, VR: vr, VT: vt}
}

func FromPolar(p PolarState) State {
	x := p.R * math.Cos(p.Theta)
	y := p.R * math.Sin(p.Theta)
	vx := p.VR*math.Cos(p.Theta) - p.VT*math.Sin(p.Theta)
	vy := p.VR*math.Sin(p.Theta) + p.VT*math.Cos(p.Theta)
	return State{
		R: RVector{X: x, Y: y, Z: 0},
		V: VVector{X: vx, Y: vy, Z: 0},
	}
}

func (p PolarState) AngularMomentumPerMass() float64 {
	return p.R * p.VT
}

func (p PolarState) SpecificEnergy(mu float64) float64 {
	return (p.VR*p.VR+p.VT*p.VT)/2 - mu/p.R
}

func (p PolarState) SemiMajor(mu float64) float64 {
	energy := p.SpecificEnergy(mu)
	if energy >= 0 {
		return math.Inf(1)
	}
	return -mu / (2 * energy)
}

func (p PolarState) Eccentricity(mu float64) float64 {
	h := p.AngularMomentumPerMass()
	energy := p.SpecificEnergy(mu)
	if energy >= 0 {
		return math.Inf(1)
	}
	return math.Sqrt(1 + 2*energy*h*h/(mu*mu))
}

func (p PolarState) RadiusOfPerigee(mu float64) float64 {
	h := p.AngularMomentumPerMass()
	e := p.Eccentricity(mu)
	if e >= 1 {
		return 0
	}
	pLatus := h * h / mu
	return pLatus / (1 + e)
}

func (p PolarState) RadiusOfApogee(mu float64) float64 {
	h := p.AngularMomentumPerMass()
	e := p.Eccentricity(mu)
	if e >= 1 {
		return math.Inf(1)
	}
	pLatus := h * h / mu
	return pLatus / (1 - e)
}

func Radii(p PolarState, mu float64) (float64, float64) {
	return p.RadiusOfPerigee(mu), p.RadiusOfApogee(mu)
}

func CheckPolarConsistency(s State, mu float64) bool {
	p := ToPolar(s)
	back := FromPolar(p)
	return math.Abs(back.R.X-s.R.X) < 1e-6 &&
		math.Abs(back.V.Y-s.V.Y) < 1e-6
}

func elementsFromPolar(p PolarState, mu float64) (elements.Elements, error) {
	a := p.SemiMajor(mu)
	e := p.Eccentricity(mu)
	if e >= 1 {
		return elements.Elements{}, elements.ErrOrbitTypeUnsupported
	}
	return elements.New(a, e, 0, 0, 0, 0)
}
