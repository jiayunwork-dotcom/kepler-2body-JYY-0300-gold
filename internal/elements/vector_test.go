package elements

import (
	"math"
	"testing"
)

func TestVectorOps(t *testing.T) {
	a := Vec3{X: 1, Y: 2, Z: 3}
	b := Vec3{X: 4, Y: 5, Z: 6}
	if math.Abs(a.Norm()-math.Sqrt(14)) > 1e-12 {
		t.Fatalf("norm wrong: %v", a.Norm())
	}
	if a.Dot(b) != 32 {
		t.Fatalf("dot wrong: %v", a.Dot(b))
	}
	c := a.Cross(b)
	if c.X != -3 || c.Y != 6 || c.Z != -3 {
		t.Fatalf("cross wrong: %+v", c)
	}
}

func TestAngularMomentum(t *testing.T) {
	r := Vec3{X: 7e6, Y: 0, Z: 0}
	v := Vec3{X: 0, Y: 7545.6, Z: 0}
	h := AngularMomentum(r, v)
	if math.Abs(h.Z-7e6*7545.6) > 1e-3 {
		t.Fatalf("h wrong: %+v", h)
	}
}

func TestSpecificEnergy(t *testing.T) {
	mu := 3.986004418e14
	r := Vec3{X: 7e6, Y: 0, Z: 0}
	v := Vec3{X: 0, Y: 7545.6, Z: 0}
	energy := SpecificEnergy(r, v, mu)
	want := 7545.6*7545.6/2 - mu/7e6
	if math.Abs(energy-want) > 1e-6 {
		t.Fatalf("energy want %v, got %v", want, energy)
	}
}

func TestEccentricityVector(t *testing.T) {
	mu := 3.986004418e14
	// circular orbit => e vector ~ 0
	r := Vec3{X: 7e6, Y: 0, Z: 0}
	v := Vec3{X: 0, Y: math.Sqrt(mu / 7e6), Z: 0}
	eVec := EccentricityVector(r, v, mu)
	if eVec.Norm() > 1e-6 {
		t.Fatalf("circular e should be ~0, got %v", eVec.Norm())
	}
}

func TestEccentricityVectorElliptic(t *testing.T) {
	mu := 3.986004418e14
	a := 26560000.0
	e := 0.7
	p := a * (1 - e*e)
	rPeri := a * (1 - e)
	vPeri := math.Sqrt(mu/p) * (1 + e)
	r := Vec3{X: rPeri, Y: 0, Z: 0}
	v := Vec3{X: 0, Y: vPeri, Z: 0}
	eVec := EccentricityVector(r, v, mu)
	if math.Abs(eVec.Norm()-e) > 1e-6 {
		t.Fatalf("e vector norm want %v, got %v", e, eVec.Norm())
	}
}

func TestSemiMajorFromEnergy(t *testing.T) {
	mu := 3.986004418e14
	energy := -mu / (2 * 7e6)
	a := SemiMajorFromEnergy(energy, mu)
	if math.Abs(a-7e6) > 1e-6 {
		t.Fatalf("a want 7e6, got %v", a)
	}
}

func TestAngleBetween(t *testing.T) {
	a := Vec3{X: 1, Y: 0, Z: 0}
	b := Vec3{X: 0, Y: 1, Z: 0}
	if math.Abs(AngleBetween(a, b)-math.Pi/2) > 1e-12 {
		t.Fatal("angle between perpendicular should be pi/2")
	}
}

func TestArgumentOfLatitude(t *testing.T) {
	el, _ := New(7e6, 0.01, 0, 0, 0.5, 0.3)
	if math.Abs(ArgumentOfLatitude(el)-0.8) > 1e-12 {
		t.Fatalf("argument of latitude want 0.8, got %v", ArgumentOfLatitude(el))
	}
}

func TestMeanMotionDeg(t *testing.T) {
	mu := 3.986004418e14
	n := MeanMotionDeg(mu, 7e6)
	if n <= 0 {
		t.Fatalf("mean motion should be positive: %v", n)
	}
}

func TestTimeSincePerigee(t *testing.T) {
	mu := 3.986004418e14
	el, _ := New(7e6, 0.01, 0, 0, 0, 0)
	m := 0.5
	tt := TimeSincePerigee(m, mu, el.A)
	if tt <= 0 {
		t.Fatalf("time should be positive: %v", tt)
	}
}
