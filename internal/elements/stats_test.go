package elements

import (
	"math"
	"testing"
)

func TestStatistics(t *testing.T) {
	el, _ := New(7e6, 0.3, 0, 0, 0, 0)
	s := Statistics(el, 3.986004418e14)
	if s.Period <= 0 || s.Apogee <= s.Perigee {
		t.Fatalf("stats invalid: %+v", s)
	}
}

func TestAltitudes(t *testing.T) {
	el, _ := New(7e6, 0.3, 0, 0, 0, 0)
	s := Statistics(el, 3.986004418e14)
	hp, ha := s.Altitudes(6.371e6)
	// perigee 4.9e6 < Earth radius 6.371e6, so perigee altitude is negative
	if hp >= 0 {
		t.Fatalf("perigee altitude should be negative: %v", hp)
	}
	if ha <= hp {
		t.Fatalf("apogee altitude should exceed perigee: %v %v", hp, ha)
	}
}

func TestEccentricityFromRadii(t *testing.T) {
	e := EccentricityFromRadii(4.2e6, 7.8e6)
	want := (7.8e6 - 4.2e6) / (7.8e6 + 4.2e6)
	if math.Abs(e-want) > 1e-12 {
		t.Fatalf("e want %v, got %v", want, e)
	}
}

func TestSemiMajorFromRadii(t *testing.T) {
	a := SemiMajorFromRadii(4e6, 8e6)
	if a != 6e6 {
		t.Fatalf("a want 6e6, got %v", a)
	}
}

func TestEscapeFromRadius(t *testing.T) {
	ve := EscapeFromRadius(7e6, 3.986004418e14)
	vc := CircularSpeedFromRadius(7e6, 3.986004418e14)
	if ve <= vc {
		t.Fatal("escape speed should exceed circular")
	}
}

func TestOrbitTypeFromEnergy(t *testing.T) {
	if OrbitTypeFromEnergy(-1) != "bound" {
		t.Fatal("-1 should be bound")
	}
	if OrbitTypeFromEnergy(1) != "hyperbolic" {
		t.Fatal("+1 should be hyperbolic")
	}
}

func TestImpactParameter(t *testing.T) {
	b := ImpactParameter(7e6, 7545.6, 3.986004418e14)
	if b <= 0 {
		t.Fatalf("impact parameter invalid: %v", b)
	}
}

func TestDeflectionAngle(t *testing.T) {
	theta := DeflectionAngle(1e8, 3.986004418e14, 3000)
	if theta <= 0 {
		t.Fatalf("deflection should be positive: %v", theta)
	}
}

func TestCheckPeriodFormula(t *testing.T) {
	el, _ := New(7e6, 0.01, 0, 0, 0, 0)
	s := Statistics(el, 3.986004418e14)
	if !s.CheckPeriodFormula(3.986004418e14) {
		t.Fatal("period formula check failed")
	}
}
