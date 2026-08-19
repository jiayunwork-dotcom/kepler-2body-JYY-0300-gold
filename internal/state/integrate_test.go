package state

import (
	"math"
	"testing"

	"kepler-2body/internal/elements"
)

func TestTwoBodyAcceleration(t *testing.T) {
	r := RVector{X: 7e6, Y: 0, Z: 0}
	a := TwoBodyAcceleration(r, mu)
	want := -mu / (7e6 * 7e6)
	if math.Abs(a.X-want) > 1e-6 {
		t.Fatalf("acceleration want %v, got %v", want, a.X)
	}
	if a.Y != 0 || a.Z != 0 {
		t.Fatalf("acceleration should be along x: %+v", a)
	}
}

func TestRK4ConservesEnergy(t *testing.T) {
	el, _ := elements.New(26560000, 0.7, 0, 0, 0, 0)
	s, err := FromElements(el, mu)
	if err != nil {
		t.Fatalf("FromElements: %v", err)
	}
	e0 := s.SpecificEnergy(mu)
	period := el.Period(mu)
	dt := period / 720
	final := IntegrateSteps(s, mu, dt, 720)
	e1 := final.SpecificEnergy(mu)
	if math.Abs(e1-e0)/math.Abs(e0) > 1e-6 {
		t.Fatalf("energy drift: %v -> %v", e0, e1)
	}
}

func TestRK4ConservesAngularMomentum(t *testing.T) {
	el, _ := elements.New(26560000, 0.7, 1.0, 2.0, 0.5, 1.0)
	s, _ := FromElements(el, mu)
	h0 := s.AngularMomentum().Norm()
	period := el.Period(mu)
	dt := period / 720
	final := IntegrateSteps(s, mu, dt, 720)
	h1 := final.AngularMomentum().Norm()
	if math.Abs(h1-h0)/h0 > 1e-7 {
		t.Fatalf("angular momentum drift: %v -> %v", h0, h1)
	}
}

func TestPropagateOrbitReturns(t *testing.T) {
	el, _ := elements.New(7e6, 0.3, 0.5, 0.8, 0.4, 1.2)
	s, err := PropagateOrbit(el, mu, 10, 10)
	if err != nil {
		t.Fatalf("PropagateOrbit: %v", err)
	}
	if s.NormR() <= 0 {
		t.Fatal("propagated state invalid")
	}
}

func TestDerivativeOf(t *testing.T) {
	s := State{
		R: RVector{X: 7e6, Y: 0, Z: 0},
		V: VVector{X: 0, Y: 7545.6, Z: 0},
	}
	d := DerivativeOf(s, mu)
	if math.Abs(d.Rdot.X-0) > 1e-9 || math.Abs(d.Rdot.Y-7545.6) > 1e-9 {
		t.Fatalf("rdot wrong: %+v", d.Rdot)
	}
	if d.Vdot.X >= 0 {
		t.Fatalf("vdot should point inward: %+v", d.Vdot)
	}
}

func TestConservedQuantities(t *testing.T) {
	el, _ := elements.New(26560000, 0.7, 1.0, 2.0, 0.5, 1.0)
	s, _ := FromElements(el, mu)
	if ConservedEnergy(s, mu) >= 0 {
		t.Fatal("bound orbit should have negative energy")
	}
	if ConservedAngularMomentum(s).Norm() <= 0 {
		t.Fatal("angular momentum should be positive")
	}
}

func TestIntegrateSmall(t *testing.T) {
	s := State{
		R: RVector{X: 7e6, Y: 0, Z: 0},
		V: VVector{X: 0, Y: 7545.6, Z: 0},
	}
	out := IntegrateSteps(s, mu, 1, 1)
	if math.IsNaN(out.R.X) || math.IsNaN(out.V.Y) {
		t.Fatal("integration produced NaN")
	}
}
