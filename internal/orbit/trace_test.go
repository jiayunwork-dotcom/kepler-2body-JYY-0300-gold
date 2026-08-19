package orbit

import (
	"math"
	"testing"

	"kepler-2body/internal/elements"
)

func TestTraceOrbit(t *testing.T) {
	el, _ := elements.New(7e6, 0.01, 0, 0, 0, 0)
	chain := TraceOrbit(el, mu, 1000, 100)
	if chain.Length() < 5 {
		t.Fatalf("chain too short: %d", chain.Length())
	}
}

func TestTraceRadiusExtrema(t *testing.T) {
	el, _ := elements.New(7e6, 0.7, 0, 0, 0, 0)
	chain := TraceOrbit(el, mu, 20000, 100)
	min, max := chain.RadiusExtrema()
	if min > 7e6*0.3*1.01 || max < 7e6*1.7*0.99 {
		t.Fatalf("extrema out of range: %v %v", min, max)
	}
}

func TestTraceAverageRadius(t *testing.T) {
	el, _ := elements.New(7e6, 0.01, 0, 0, 0, 0)
	chain := TraceOrbit(el, mu, 20000, 100)
	avg := chain.AverageRadius()
	if avg <= 0 || math.Abs(avg-7e6) > 7e6*0.1 {
		t.Fatalf("average radius wrong: %v", avg)
	}
}

func TestEnergyAlongChain(t *testing.T) {
	el, _ := elements.New(7e6, 0.5, 0, 0, 0, 0)
	if !EnergyAlongChain(el, mu) {
		t.Fatal("energy should be conserved along orbit")
	}
}

func TestPeriodChain(t *testing.T) {
	el, _ := elements.New(7e6, 0.01, 0, 0, 0, 0)
	p := PeriodChain(el, mu)
	if p <= 0 {
		t.Fatalf("period invalid: %v", p)
	}
}

func TestRadiusAt(t *testing.T) {
	el, _ := elements.New(7e6, 0.01, 0, 0, 0, 0)
	chain := TraceOrbit(el, mu, 20000, 100)
	if _, ok := chain.RadiusAt(0); !ok {
		t.Fatal("radius at t=0 should exist")
	}
}

func TestCrossesXAxis(t *testing.T) {
	el, _ := elements.New(7e6, 0.7, 0, 0, 0, 0)
	period := el.Period(mu)
	chain := TraceOrbit(el, mu, 3*period, 100)
	// eccentric orbit crosses the apsidal line twice per period
	if chain.CrossesXAxis() < 5 {
		t.Fatalf("should cross x-axis at least 5 times over 3 periods, got %d", chain.CrossesXAxis())
	}
}

func TestRadiusMonotonic(t *testing.T) {
	el, _ := elements.New(7e6, 0.7, 0, 0, 0, 0)
	// half a period starting at perigee: radius increases then decreases
	if RadiusMonotonic(el, mu, 500, 50) {
		t.Fatal("radius should not be monotonic over full orbit")
	}
}
