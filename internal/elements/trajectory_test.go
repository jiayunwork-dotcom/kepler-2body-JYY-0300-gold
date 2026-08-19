package elements

import (
	"math"
	"testing"
)

func TestOrbitPoints(t *testing.T) {
	el, _ := New(7e6, 0.01, 0, 0, 0, 0)
	pts := OrbitPoints(el, 3.986004418e14, 0, 100, 10)
	if len(pts) != 10 {
		t.Fatalf("want 10 points, got %d", len(pts))
	}
	if pts[0].R <= 0 {
		t.Fatalf("radius invalid: %v", pts[0].R)
	}
}

func TestRadiusExtrema(t *testing.T) {
	el, _ := New(7e6, 0.5, 0, 0, 0, 0)
	min, max := RadiusExtrema(el)
	if math.Abs(min-el.Perigee()) > 1e-9 || math.Abs(max-el.Apogee()) > 1e-9 {
		t.Fatalf("extrema wrong: %v %v", min, max)
	}
}

func TestOrbitalSpeed(t *testing.T) {
	el, _ := New(7e6, 0.5, 0, 0, 0, 0)
	mu := 3.986004418e14
	vPeri := OrbitalSpeed(el, 0, mu)
	vApo := OrbitalSpeed(el, math.Pi, mu)
	if vPeri <= vApo {
		t.Fatalf("perigee speed should exceed apogee: %v vs %v", vPeri, vApo)
	}
}

func TestEnergyConservation(t *testing.T) {
	el, _ := New(7e6, 0.5, 0, 0, 0, 0)
	if !EnergyConservation(el, 3.986004418e14) {
		t.Fatal("energy should be conserved")
	}
}

func TestSemiMinor(t *testing.T) {
	el, _ := New(7e6, 0.5, 0, 0, 0, 0)
	b := SemiMinor(el)
	if b <= 0 || b >= el.A {
		t.Fatalf("semi-minor out of range: %v", b)
	}
}

func TestLinearEccentricity(t *testing.T) {
	el, _ := New(7e6, 0.5, 0, 0, 0, 0)
	c := LinearEccentricity(el)
	if math.Abs(c-3.5e6) > 1e-6 {
		t.Fatalf("linear eccentricity want 3.5e6, got %v", c)
	}
}

func TestSecondEccentricity(t *testing.T) {
	el, _ := New(7e6, 0.5, 0, 0, 0, 0)
	e2 := SecondEccentricity(el)
	if e2 <= el.E {
		t.Fatalf("second eccentricity should exceed first: %v vs %v", e2, el.E)
	}
}

func TestRotatorApply(t *testing.T) {
	el, _ := New(7e6, 0.5, 0.5, 1.0, 0.3, 0.8)
	rot := RotatorOf(el)
	x, y, z := rot.Apply(1, 0, 0)
	if math.IsNaN(x) || math.IsNaN(y) || math.IsNaN(z) {
		t.Fatal("rotation produced NaN")
	}
}

func TestRotatorInverse(t *testing.T) {
	el, _ := New(7e6, 0.5, 0.5, 1.0, 0.3, 0.8)
	rot := RotatorOf(el)
	x, y, z := rot.Apply(1, 2, 3)
	xb, yb, zb := rot.Inverse(x, y, z)
	if math.Abs(xb-1) > 1e-9 || math.Abs(yb-2) > 1e-9 || math.Abs(zb-3) > 1e-9 {
		t.Fatalf("rotation inverse failed: %v %v %v", xb, yb, zb)
	}
}

func TestPerifocalVelocity(t *testing.T) {
	el, _ := New(7e6, 0.5, 0, 0, 0, 0)
	mu := 3.986004418e14
	_, vy := PerifocalVelocity(el, 0, mu)
	if vy <= 0 {
		t.Fatalf("perifocal vy at perigee should be positive: %v", vy)
	}
}

func TestRadialSpeedAt(t *testing.T) {
	el, _ := New(7e6, 0.5, 0, 0, 0, 0)
	mu := 3.986004418e14
	if RadialSpeedAt(el, 0, mu) != 0 {
		t.Fatal("radial speed at perigee should be 0")
	}
	if RadialSpeedAt(el, math.Pi/2, mu) <= 0 {
		t.Fatal("radial speed at nu=pi/2 should be positive")
	}
}
