package elements

import (
	"errors"
	"math"
	"testing"
)

func TestSolveKeplerCircular(t *testing.T) {
	for _, m := range []float64{0, 0.5, math.Pi, 3} {
		E, err := SolveKepler(m, 0)
		if err != nil {
			t.Fatalf("SolveKepler: %v", err)
		}
		if math.Abs(E-NormalizeMean(m)) > 1e-12 {
			t.Fatalf("circular E should equal M: M=%v E=%v", m, E)
		}
	}
}

func TestSolveKeplerEccentric(t *testing.T) {
	e := 0.5
	m := 1.0
	E, err := SolveKepler(m, e)
	if err != nil {
		t.Fatalf("SolveKepler: %v", err)
	}
	residual := E - e*math.Sin(E) - NormalizeMean(m)
	if math.Abs(residual) > 1e-10 {
		t.Fatalf("kepler residual %e too large", residual)
	}
}

func TestKeplerHighEccentricity(t *testing.T) {
	E, err := SolveKepler(2.0, 0.9)
	if err != nil {
		t.Fatalf("SolveKepler: %v", err)
	}
	residual := E - 0.9*math.Sin(E) - NormalizeMean(2.0)
	if math.Abs(residual) > 1e-10 {
		t.Fatalf("residual %e", residual)
	}
}

func TestSolveKeplerRejectsParabolic(t *testing.T) {
	if _, err := SolveKepler(1.0, 1.0); !errors.Is(err, ErrEccentricityRange) {
		t.Fatalf("e=1 should fail, got %v", err)
	}
	if _, err := SolveKepler(1.0, -0.5); !errors.Is(err, ErrEccentricityRange) {
		t.Fatalf("e<0 should fail, got %v", err)
	}
}

func TestTrueEccentricRoundTrip(t *testing.T) {
	e := 0.4
	for _, E := range []float64{0, 0.5, 1.5, 2.5} {
		nu := TrueFromEccentric(E, e)
		Eback := EccentricFromTrue(nu, e)
		if math.Abs(Eback-E) > 1e-10 {
			t.Fatalf("round trip E=%v -> nu=%v -> E=%v", E, nu, Eback)
		}
	}
}

func TestMeanEccentricRoundTrip(t *testing.T) {
	e := 0.3
	E := 1.2
	m := MeanFromEccentric(E, e)
	Eback, err := SolveKepler(m, e)
	if err != nil {
		t.Fatalf("SolveKepler: %v", err)
	}
	if math.Abs(Eback-E) > 1e-10 {
		t.Fatalf("mean round trip failed: E=%v -> m=%v -> E=%v", E, m, Eback)
	}
}

func TestNormalizeMean(t *testing.T) {
	if math.Abs(NormalizeMean(3.5)-(-2.783185307179586)) > 1e-9 {
		t.Fatalf("normalize 3.5 wrong: %v", NormalizeMean(3.5))
	}
	if math.Abs(NormalizeMean(-0.5)-(-0.5)) > 1e-12 {
		t.Fatalf("normalize -0.5 wrong: %v", NormalizeMean(-0.5))
	}
}

func TestElementsValidation(t *testing.T) {
	if _, err := New(7000e3, 0.01, 0.9, 0.5, 0.2, 0.3); err != nil {
		t.Fatalf("valid elements should pass: %v", err)
	}
	if _, err := New(-1, 0.01, 0, 0, 0, 0); !errors.Is(err, ErrNegativeSemiMajor) {
		t.Fatalf("a<0 should fail, got %v", err)
	}
	if _, err := New(7000e3, 1.2, 0, 0, 0, 0); !errors.Is(err, ErrOrbitTypeUnsupported) {
		t.Fatalf("e>=1 should fail, got %v", err)
	}
}

func TestPeriod(t *testing.T) {
	mu := 3.986004418e14
	el, _ := New(7e6, 0.01, 0, 0, 0, 0)
	period := el.Period(mu)
	want := 2 * math.Pi * math.Sqrt(7e6*7e6*7e6/mu)
	if math.Abs(period-want)/want > 1e-12 {
		t.Fatalf("period want %v, got %v", want, period)
	}
}

func TestRadiusAtNu(t *testing.T) {
	el, _ := New(7e6, 0.5, 0, 0, 0, 0)
	r0 := el.RadiusAtNu()
	if math.Abs(r0-el.Perigee()) > 1e-9 {
		t.Fatalf("r(nu=0) should equal perigee: %v vs %v", r0, el.Perigee())
	}
	rpi := el.RadiusAtNuAt(math.Pi)
	if math.Abs(rpi-el.Apogee()) > 1e-9 {
		t.Fatalf("r(nu=pi) should equal apogee: %v vs %v", rpi, el.Apogee())
	}
}
