package state

import (
	"math"

	"kepler-2body/internal/elements"
)

type Derivative struct {
	Rdot VVector
	Vdot VVector
}

func TwoBodyAcceleration(r RVector, mu float64) VVector {
	rNorm := math.Hypot(math.Hypot(r.X, r.Y), r.Z)
	if rNorm == 0 {
		return VVector{}
	}
	f := -mu / (rNorm * rNorm * rNorm)
	return VVector{X: f * r.X, Y: f * r.Y, Z: f * r.Z}
}

func DerivativeOf(s State, mu float64) Derivative {
	return Derivative{
		Rdot: s.V,
		Vdot: TwoBodyAcceleration(s.R, mu),
	}
}

func IntegrateRK4(s State, mu, dt float64) State {
	k1 := DerivativeOf(s, mu)
	s2 := State{
		R: addR(s.R, scaleV(k1.Rdot, dt/2)),
		V: addV(s.V, scaleV(k1.Vdot, dt/2)),
	}
	k2 := DerivativeOf(s2, mu)
	s3 := State{
		R: addR(s.R, scaleV(k2.Rdot, dt/2)),
		V: addV(s.V, scaleV(k2.Vdot, dt/2)),
	}
	k3 := DerivativeOf(s3, mu)
	s4 := State{
		R: addR(s.R, scaleV(k3.Rdot, dt)),
		V: addV(s.V, scaleV(k3.Vdot, dt)),
	}
	k4 := DerivativeOf(s4, mu)

	rdot := scaleV(addV(addV(k1.Rdot, scaleV(k2.Rdot, 2)), addV(scaleV(k3.Rdot, 2), k4.Rdot)), dt/6)
	vdot := scaleV(addV(addV(k1.Vdot, scaleV(k2.Vdot, 2)), addV(scaleV(k3.Vdot, 2), k4.Vdot)), dt/6)
	return State{
		R: addR(s.R, rdot),
		V: addV(s.V, vdot),
	}
}

func IntegrateSteps(s State, mu, dt float64, steps int) State {
	cur := s
	for i := 0; i < steps; i++ {
		cur = IntegrateRK4(cur, mu, dt)
	}
	return cur
}

func addR(a RVector, b VVector) RVector {
	return RVector{X: a.X + b.X, Y: a.Y + b.Y, Z: a.Z + b.Z}
}

func addV(a, b VVector) VVector {
	return VVector{X: a.X + b.X, Y: a.Y + b.Y, Z: a.Z + b.Z}
}

func scaleR(v RVector, s float64) RVector {
	return RVector{X: v.X * s, Y: v.Y * s, Z: v.Z * s}
}

func scaleV(v VVector, s float64) VVector {
	return VVector{X: v.X * s, Y: v.Y * s, Z: v.Z * s}
}

func PropagateOrbit(el elements.Elements, mu, dt float64, steps int) (State, error) {
	s, err := FromElements(el, mu)
	if err != nil {
		return State{}, err
	}
	return IntegrateSteps(s, mu, dt, steps), nil
}

func ConservedEnergy(s State, mu float64) float64 {
	return s.SpecificEnergy(mu)
}

func ConservedAngularMomentum(s State) elements.Vec3 {
	return s.AngularMomentum()
}
