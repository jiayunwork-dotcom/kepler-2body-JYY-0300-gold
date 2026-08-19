package elements

import "math"

type Vec3 struct {
	X float64
	Y float64
	Z float64
}

func (v Vec3) Norm() float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y + v.Z*v.Z)
}

func (v Vec3) Dot(o Vec3) float64 {
	return v.X*o.X + v.Y*o.Y + v.Z*o.Z
}

func (v Vec3) Cross(o Vec3) Vec3 {
	return Vec3{
		X: v.Y*o.Z - v.Z*o.Y,
		Y: v.Z*o.X - v.X*o.Z,
		Z: v.X*o.Y - v.Y*o.X,
	}
}

func (v Vec3) Scale(s float64) Vec3 {
	return Vec3{X: v.X * s, Y: v.Y * s, Z: v.Z * s}
}

func (v Vec3) Add(o Vec3) Vec3 {
	return Vec3{X: v.X + o.X, Y: v.Y + o.Y, Z: v.Z + o.Z}
}

func (v Vec3) Sub(o Vec3) Vec3 {
	return Vec3{X: v.X - o.X, Y: v.Y - o.Y, Z: v.Z - o.Z}
}

func (v Vec3) Normalized() Vec3 {
	n := v.Norm()
	if n == 0 {
		return Vec3{}
	}
	return v.Scale(1 / n)
}

func (v Vec3) IsFinite() bool {
	return !math.IsNaN(v.X) && !math.IsNaN(v.Y) && !math.IsNaN(v.Z) &&
		!math.IsInf(v.X, 0) && !math.IsInf(v.Y, 0) && !math.IsInf(v.Z, 0)
}

func ZAxis() Vec3 {
	return Vec3{X: 0, Y: 0, Z: 1}
}

func XAxis() Vec3 {
	return Vec3{X: 1, Y: 0, Z: 0}
}

func AngleBetween(a, b Vec3) float64 {
	na := a.Norm()
	nb := b.Norm()
	if na == 0 || nb == 0 {
		return 0
	}
	cos := a.Dot(b) / (na * nb)
	if cos > 1 {
		cos = 1
	}
	if cos < -1 {
		cos = -1
	}
	return math.Acos(cos)
}

func EccentricityVector(r, v Vec3, mu float64) Vec3 {
	rNorm := r.Norm()
	if rNorm == 0 {
		return Vec3{}
	}
	h := r.Cross(v)
	vCrossH := v.Cross(h)
	first := vCrossH.Scale(1 / mu)
	second := r.Scale(1 / rNorm)
	return first.Sub(second)
}

func AngularMomentum(r, v Vec3) Vec3 {
	return r.Cross(v)
}

func SpecificEnergy(r, v Vec3, mu float64) float64 {
	rNorm := r.Norm()
	if rNorm == 0 {
		return 0
	}
	return v.Dot(v)/2 - mu/rNorm
}

func SemiMajorFromEnergy(energy, mu float64) float64 {
	if energy >= 0 {
		return math.Inf(1)
	}
	return -mu / (2 * energy)
}
