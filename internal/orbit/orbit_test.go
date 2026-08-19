package orbit

import (
	"math"
	"testing"

	"kepler-2body/internal/elements"
	"kepler-2body/internal/state"
)

const mu = 3.986004418e14

func TestPropagateLeo(t *testing.T) {
	el, _ := elements.New(7e6, 0.01, 0.9, 0.5, 0.2, 0.3)
	res, err := Propagate(el, 0.3, mu)
	if err != nil {
		t.Fatalf("Propagate: %v", err)
	}
	if res.Period <= 0 {
		t.Fatalf("period invalid: %v", res.Period)
	}
	if !RadiusMatches(res.Elements, res.State) {
		t.Fatal("radius from elements should match state |r|")
	}
}

func TestLeoPeriodMatchesFormula(t *testing.T) {
	el, _ := elements.New(7e6, 0.01, 0.9, 0.5, 0.2, 0.3)
	res, err := Propagate(el, 0.3, mu)
	if err != nil {
		t.Fatalf("Propagate: %v", err)
	}
	want := 2 * math.Pi * math.Sqrt(7e6*7e6*7e6/mu)
	if relDiff(res.Period, want) > 1e-12 {
		t.Fatalf("period want %v, got %v", want, res.Period)
	}
}

func TestVisVivaCheck(t *testing.T) {
	el, _ := elements.New(7e6, 0.3, 0.5, 0.8, 0.4, 1.2)
	res, _ := Propagate(el, 1.0, mu)
	if !VivisCheck(res.State, mu) {
		t.Fatal("vis-viva should hold")
	}
}

func TestEnergyMatchesSemiMajor(t *testing.T) {
	el, _ := elements.New(26560000, 0.7, 1.4, 2.2, 3.5, 1.0)
	res, _ := Propagate(el, 0.8, mu)
	if !EnergyMatchesSemiMajor(res.State, mu) {
		t.Fatal("energy should match semi-major axis")
	}
}

func TestAngularMomentumMatches(t *testing.T) {
	el, _ := elements.New(7e6, 0.3, 0.5, 0.8, 0.4, 1.2)
	res, _ := Propagate(el, 1.0, mu)
	if !AngularMomentumMatches(el, res.State, mu) {
		t.Fatal("h should match sqrt(mu*p)")
	}
}

func TestRoundTripError(t *testing.T) {
	el, _ := elements.New(26560000, 0.7, 1.4, 2.2, 3.5, 1.0)
	err := RoundTripError(el, mu)
	if err > 1e-8 {
		t.Fatalf("round trip error too large: %v", err)
	}
}

func TestPropagateFromState(t *testing.T) {
	st := state.State{
		R: state.RVector{X: 7e6, Y: 0, Z: 0},
		V: state.VVector{X: 0, Y: 7545.6, Z: 1000},
	}
	res, err := PropagateState(st, mu)
	if err != nil {
		t.Fatalf("PropagateState: %v", err)
	}
	if res.Period <= 0 || res.Energy >= 0 {
		t.Fatalf("result invalid: %+v", res)
	}
}

func TestCircularOrbit(t *testing.T) {
	c := CircularOrbit(7e6, mu)
	if math.Abs(c.Speed-math.Sqrt(mu/7e6)) > 1e-9 {
		t.Fatalf("circular speed wrong: %v", c.Speed)
	}
	el := c.Elements()
	if !IsCircular(el.E) {
		t.Fatalf("circular orbit should have e=0, got %v", el.E)
	}
}

func TestHohmannDeltaV(t *testing.T) {
	dv := HohmannDeltaV(7e6, 4.2e7, mu)
	if dv <= 0 {
		t.Fatalf("Hohmann delta-v should be positive: %v", dv)
	}
}

func TestTransferTime(t *testing.T) {
	tt := TransferTime(7e6, 4.2e7, mu)
	if tt <= 0 {
		t.Fatalf("transfer time should be positive: %v", tt)
	}
}

func TestEscapeSpeed(t *testing.T) {
	ve := EscapeSpeed(7e6, mu)
	if ve <= 0 {
		t.Fatalf("escape speed should be positive: %v", ve)
	}
	if ve <= CircularSpeed(7e6, mu) {
		t.Fatal("escape speed should exceed circular")
	}
}

func relDiff(a, b float64) float64 {
	den := math.Max(math.Abs(a), math.Abs(b))
	if den == 0 {
		return 0
	}
	return math.Abs(a-b) / den
}
