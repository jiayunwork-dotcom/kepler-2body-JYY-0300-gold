package orbit

import (
	"math"
	"testing"

	"kepler-2body/internal/elements"
	"kepler-2body/internal/state"
)

func TestCompareStates(t *testing.T) {
	el, _ := elements.New(7e6, 0.01, 0.5, 0.8, 0.4, 1.2)
	st, _ := state.FromElements(el, mu)
	c := CompareStates(st, st)
	if c.PosDiff != 0 || c.VelDiff != 0 {
		t.Fatalf("identical states should compare equal: %+v", c)
	}
}

func TestElementsEqual(t *testing.T) {
	a, _ := elements.New(7e6, 0.01, 0.5, 0.8, 0.4, 1.2)
	b, _ := elements.New(7e6, 0.01, 0.5, 0.8, 0.4, 1.2)
	if !ElementsEqual(a, b, 1e-9) {
		t.Fatal("identical elements should be equal")
	}
}

func TestStateFromMean(t *testing.T) {
	el, _ := elements.New(7e6, 0.01, 0.5, 0.8, 0.4, 1.2)
	st, err := StateFromMean(el, 0.3, mu)
	if err != nil {
		t.Fatalf("StateFromMean: %v", err)
	}
	if st.NormR() <= 0 {
		t.Fatal("state invalid")
	}
}

func TestVisVivaFromSMA(t *testing.T) {
	el, _ := elements.New(7e6, 0.3, 0.5, 0.8, 0.4, 1.2)
	st, _ := state.FromElements(el, mu)
	if !CheckVisVivaA(st, el.A, mu) {
		t.Fatal("vis-viva with explicit a should hold")
	}
}

func TestSMAFromPeriod(t *testing.T) {
	a := SMAFromPeriod(5400, mu)
	if a <= 0 {
		t.Fatalf("SMA invalid: %v", a)
	}
}

func TestAnomaliesFromRV(t *testing.T) {
	el, _ := elements.New(26560000, 0.7, 1.4, 2.2, 3.5, 1.0)
	st, _ := state.FromElements(el, mu)
	nu, err := TrueAnomalyFromRV(st, mu)
	if err != nil {
		t.Fatalf("TrueAnomalyFromRV: %v", err)
	}
	if math.Abs(angDiffT(nu, el.Nu)) > 1e-8 {
		t.Fatalf("nu mismatch: %v vs %v", nu, el.Nu)
	}
}

func TestMeanAnomalyFromRV(t *testing.T) {
	el, _ := elements.New(26560000, 0.7, 1.4, 2.2, 3.5, 1.0)
	st, _ := state.FromElements(el, mu)
	m, err := MeanAnomalyFromRV(st, mu)
	if err != nil {
		t.Fatalf("MeanAnomalyFromRV: %v", err)
	}
	if math.IsNaN(m) {
		t.Fatal("mean anomaly NaN")
	}
}

func TestRK4ConservesEnergy(t *testing.T) {
	el, _ := elements.New(26560000, 0.7, 0, 0, 0, 0)
	st, _ := state.FromElements(el, mu)
	e0 := st.SpecificEnergy(mu)
	// one full period in small steps
	period := el.Period(mu)
	steps := 720
	dt := period / float64(steps)
	final := state.IntegrateSteps(st, mu, dt, steps)
	e1 := final.SpecificEnergy(mu)
	if math.Abs(e1-e0)/math.Abs(e0) > 1e-6 {
		t.Fatalf("energy drift after one period: %v -> %v", e0, e1)
	}
}

func TestTwoBodyAcceleration(t *testing.T) {
	r := state.RVector{X: 7e6, Y: 0, Z: 0}
	a := state.TwoBodyAcceleration(r, mu)
	want := -mu / (7e6 * 7e6)
	if math.Abs(a.X-want) > 1e-6 {
		t.Fatalf("acceleration want %v, got %v", want, a.X)
	}
}

func angDiffT(a, b float64) float64 {
	d := math.Abs(a - b)
	for d > math.Pi {
		d -= 2 * math.Pi
	}
	return math.Abs(d)
}
