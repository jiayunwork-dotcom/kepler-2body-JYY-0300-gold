package state

import (
	"math"

	"kepler-2body/internal/elements"
)

type RVector struct {
	X float64
	Y float64
	Z float64
}

type VVector struct {
	X float64
	Y float64
	Z float64
}

type State struct {
	R RVector
	V VVector
}

func (s State) NormR() float64 {
	return math.Sqrt(s.R.X*s.R.X + s.R.Y*s.R.Y + s.R.Z*s.R.Z)
}

func (s State) NormV() float64 {
	return math.Sqrt(s.V.X*s.V.X + s.V.Y*s.V.Y + s.V.Z*s.V.Z)
}

func (s State) AngularMomentum() elements.Vec3 {
	r := elements.Vec3{X: s.R.X, Y: s.R.Y, Z: s.R.Z}
	v := elements.Vec3{X: s.V.X, Y: s.V.Y, Z: s.V.Z}
	return r.Cross(v)
}

func (s State) SpecificEnergy(mu float64) float64 {
	return s.NormV()*s.NormV()/2 - mu/s.NormR()
}

func (s State) SemiMajor(mu float64) float64 {
	energy := s.SpecificEnergy(mu)
	if energy >= 0 {
		return math.Inf(1)
	}
	return -mu / (2 * energy)
}

func (s State) Eccentricity(mu float64) float64 {
	r := elements.Vec3{X: s.R.X, Y: s.R.Y, Z: s.R.Z}
	v := elements.Vec3{X: s.V.X, Y: s.V.Y, Z: s.V.Z}
	return elements.EccentricityVector(r, v, mu).Norm()
}

func RotateZ(v RVector, angle float64) RVector {
	ca := math.Cos(angle)
	sa := math.Sin(angle)
	return RVector{
		X: ca*v.X - sa*v.Y,
		Y: sa*v.X + ca*v.Y,
		Z: v.Z,
	}
}

func RotateX(v RVector, angle float64) RVector {
	ca := math.Cos(angle)
	sa := math.Sin(angle)
	return RVector{
		X: v.X,
		Y: ca*v.Y - sa*v.Z,
		Z: sa*v.Y + ca*v.Z,
	}
}

func RotateZV(v VVector, angle float64) VVector {
	ca := math.Cos(angle)
	sa := math.Sin(angle)
	return VVector{
		X: ca*v.X - sa*v.Y,
		Y: sa*v.X + ca*v.Y,
		Z: v.Z,
	}
}

func RotateXV(v VVector, angle float64) VVector {
	ca := math.Cos(angle)
	sa := math.Sin(angle)
	return VVector{
		X: v.X,
		Y: ca*v.Y - sa*v.Z,
		Z: sa*v.Y + ca*v.Z,
	}
}

func FromElements(el elements.Elements, mu float64) (State, error) {
	if err := el.Validate(); err != nil {
		return State{}, err
	}
	p := el.SemiLatusRectum()
	r := el.RadiusAtNu()
	nu := el.Nu
	cosNu := math.Cos(nu)
	sinNu := math.Sin(nu)
	e := el.E

	// position in perifocal frame
	xPeri := r * cosNu
	yPeri := r * sinNu
	zPeri := 0.0

	// velocity in perifocal frame
	h := math.Sqrt(mu * p)
	vxPeri := -mu / h * sinNu
	vyPeri := mu / h * (e + cosNu)
	vzPeri := 0.0

	// rotate: argument of perigee (z), then inclination (x), then RAAN (z)
	r1 := RotateZ(RVector{X: xPeri, Y: yPeri, Z: zPeri}, el.W)
	r2 := RotateX(r1, el.I)
	r3 := RotateZ(r2, el.Omega)

	v1 := RotateZV(VVector{X: vxPeri, Y: vyPeri, Z: vzPeri}, el.W)
	v2 := RotateXV(v1, el.I)
	v3 := RotateZV(v2, el.Omega)

	return State{
		R: RVector{X: r3.X, Y: r3.Y, Z: r3.Z},
		V: VVector{X: v3.X, Y: v3.Y, Z: v3.Z},
	}, nil
}

func FromState(s State, mu float64) (elements.Elements, error) {
	r := elements.Vec3{X: s.R.X, Y: s.R.Y, Z: s.R.Z}
	v := elements.Vec3{X: s.V.X, Y: s.V.Y, Z: s.V.Z}
	rNorm := r.Norm()
	if rNorm == 0 {
		return elements.Elements{}, elements.ErrNegativeSemiMajor
	}

	a := s.SemiMajor(mu)
	if math.IsInf(a, 1) {
		return elements.Elements{}, elements.ErrOrbitTypeUnsupported
	}

	eVec := elements.EccentricityVector(r, v, mu)
	e := eVec.Norm()
	if e >= 1 {
		return elements.Elements{}, elements.ErrOrbitTypeUnsupported
	}

	hVec := r.Cross(v)
	hNorm := hVec.Norm()
	if hNorm == 0 {
		return elements.Elements{}, elements.ErrOrbitTypeUnsupported
	}

	// inclination
	i := math.Acos(hVec.Z / hNorm)

	// node vector n = z_hat x h
	nVec := elements.ZAxis().Cross(hVec)
	nNorm := nVec.Norm()

	omega := 0.0
	if nNorm > 1e-12 {
		cosOmega := nVec.X / nNorm
		omega = math.Acos(clamp(cosOmega))
		if nVec.Y < 0 {
			omega = 2*math.Pi - omega
		}
	}

	// argument of perigee
	w := 0.0
	if nNorm > 1e-12 && e > 1e-12 {
		cosW := nVec.Dot(eVec) / (nNorm * e)
		w = math.Acos(clamp(cosW))
		if eVec.Z < 0 {
			w = 2*math.Pi - w
		}
	}

	// true anomaly
	nu := 0.0
	if e > 1e-12 {
		cosNu := eVec.Dot(r) / (e * rNorm)
		nu = math.Acos(clamp(cosNu))
		if r.Dot(v) < 0 {
			nu = 2*math.Pi - nu
		}
	} else {
		// circular orbit: nu from argument of latitude
		u := math.Acos(clamp(r.Dot(nVec) / (rNorm * nNorm)))
		if r.Z < 0 {
			u = 2*math.Pi - u
		}
		nu = u - w
	}

	return elements.New(a, e, i, omega, w, nu)
}

func clamp(v float64) float64 {
	if v > 1 {
		return 1
	}
	if v < -1 {
		return -1
	}
	return v
}

func (s State) SpecificEnergyCheck(mu float64) float64 {
	return s.SpecificEnergy(mu) + mu/(2*s.SemiMajor(mu))
}
