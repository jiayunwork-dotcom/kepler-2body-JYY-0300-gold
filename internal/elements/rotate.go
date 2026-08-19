package elements

import "math"

type Rotator struct {
	Omega float64
	W     float64
	I     float64
}

func (r Rotator) Apply(x, y, z float64) (float64, float64, float64) {
	// perifocal -> inertial: Rz(Omega) * Rx(I) * Rz(w)
	ca := math.Cos(r.W)
	sa := math.Sin(r.W)
	cb := math.Cos(r.I)
	sb := math.Sin(r.I)
	cg := math.Cos(r.Omega)
	sg := math.Sin(r.Omega)

	x1 := ca*x - sa*y
	y1 := sa*x + ca*y
	z1 := z

	x2 := x1
	y2 := cb*y1 - sb*z1
	z2 := sb*y1 + cb*z1

	x3 := cg*x2 - sg*y2
	y3 := sg*x2 + cg*y2
	z3 := z2
	return x3, y3, z3
}

func (r Rotator) Inverse(x, y, z float64) (float64, float64, float64) {
	// inertial -> perifocal: Rz(-w) * Rx(-I) * Rz(-Omega)
	cg := math.Cos(r.Omega)
	sg := math.Sin(r.Omega)
	cb := math.Cos(r.I)
	sb := math.Sin(r.I)
	ca := math.Cos(r.W)
	sa := math.Sin(r.W)

	x1 := cg*x + sg*y
	y1 := -sg*x + cg*y
	z1 := z

	x2 := x1
	y2 := cb*y1 + sb*z1
	z2 := -sb*y1 + cb*z1

	x3 := ca*x2 + sa*y2
	y3 := -sa*x2 + ca*y2
	z3 := z2
	return x3, y3, z3
}

func RotatorOf(el Elements) Rotator {
	return Rotator{Omega: el.Omega, W: el.W, I: el.I}
}

func PerifocalPosition(el Elements, nu float64) (float64, float64) {
	r := el.RadiusAtNuAt(nu)
	return r * math.Cos(nu), r * math.Sin(nu)
}

func PerifocalVelocity(el Elements, nu, mu float64) (float64, float64) {
	p := el.SemiLatusRectum()
	h := math.Sqrt(mu * p)
	vx := -mu / h * math.Sin(nu)
	vy := mu / h * (el.E + math.Cos(nu))
	return vx, vy
}

func CheckInertial(el Elements, mu float64) bool {
	rot := RotatorOf(el)
	x, y := PerifocalPosition(el, el.Nu)
	xi, yi, zi := rot.Apply(x, y, 0)
	return !math.IsNaN(xi) && !math.IsNaN(yi) && !math.IsNaN(zi) &&
		!math.IsInf(xi, 0) && !math.IsInf(yi, 0) && !math.IsInf(zi, 0)
}
