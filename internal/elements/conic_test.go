package elements

import (
	"errors"
	"math"
	"testing"
)

func TestConicTypes(t *testing.T) {
	if (Conic{A: 7e6, E: 0, P: 7e6}).Type() != "circle" {
		t.Fatal("e=0 should be circle")
	}
	if (Conic{A: 7e6, E: 0.5, P: 5.25e6}).Type() != "ellipse" {
		t.Fatal("e=0.5 should be ellipse")
	}
	if (Conic{A: 0, E: 1, P: 1}).Type() != "parabola" {
		t.Fatal("e=1 should be parabola")
	}
	if (Conic{A: 0, E: 2, P: 1}).Type() != "hyperbola" {
		t.Fatal("e=2 should be hyperbola")
	}
}

func TestConicSupported(t *testing.T) {
	if !(Conic{E: 0.5}).Supported() {
		t.Fatal("ellipse should be supported")
	}
	if (Conic{E: 1}).Supported() {
		t.Fatal("parabola should not be supported")
	}
}

func TestConicRadiusAt(t *testing.T) {
	c := Conic{A: 7e6, E: 0.5, P: 7e6 * 0.75}
	r0 := c.RadiusAt(0)
	if math.Abs(r0-c.Pericenter()) > 1e-9 {
		t.Fatalf("radius at nu=0 should be pericenter: %v vs %v", r0, c.Pericenter())
	}
}

func TestConicValidate(t *testing.T) {
	if err := (Conic{A: 7e6, E: 0.5, P: 5e6}).Validate(); err != nil {
		t.Fatalf("valid conic should pass: %v", err)
	}
	if err := (Conic{A: 0, E: 1.5, P: 1}).Validate(); !errors.Is(err, ErrOrbitTypeUnsupported) {
		t.Fatalf("e>1 should fail, got %v", err)
	}
}

func TestConicToElements(t *testing.T) {
	c := Conic{A: 7e6, E: 0.5, P: 7e6 * 0.75}
	el, err := ToElements(c)
	if err != nil {
		t.Fatalf("ToElements: %v", err)
	}
	if math.Abs(el.A-7e6) > 1e-6 || math.Abs(el.E-0.5) > 1e-12 {
		t.Fatalf("elements wrong: %+v", el)
	}
}

func TestConicSameShape(t *testing.T) {
	a := Conic{E: 0.5}
	b := Conic{E: 0.5}
	if !a.SameShape(b) {
		t.Fatal("same e should be same shape")
	}
}

func TestConicScale(t *testing.T) {
	c := Conic{A: 7e6, E: 0.5, P: 5e6}
	s := c.Scale(2)
	if math.Abs(s.A-14e6) > 1e-6 || s.E != 0.5 {
		t.Fatalf("scale wrong: %+v", s)
	}
}

func TestConstants(t *testing.T) {
	c := EarthConstants()
	if c.MuEarth <= 0 || c.REarth <= 0 {
		t.Fatal("constants invalid")
	}
}

func TestConstantsGeoRadius(t *testing.T) {
	c := EarthConstants()
	r := c.GeostationaryRadius()
	if r <= c.REarth || r > 5e7 {
		t.Fatalf("GEO radius out of range: %v", r)
	}
}

func TestSemiMajorFromPeriod(t *testing.T) {
	mu := 3.986004418e14
	period := 5400.0
	a := SemiMajorFromPeriod(period, mu)
	back := PeriodFromSemiMajor(a, mu)
	if math.Abs(back-period)/period > 1e-12 {
		t.Fatalf("period round trip failed: %v vs %v", back, period)
	}
}

func TestGravityAtAltitude(t *testing.T) {
	g0 := GravityAtAltitude(0)
	if math.Abs(g0-9.82) > 0.1 {
		t.Fatalf("g at surface should be ~9.82, got %v", g0)
	}
}
