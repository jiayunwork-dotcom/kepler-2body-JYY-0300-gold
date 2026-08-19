package state

import (
	"math"
	"testing"
)

func TestToPolar(t *testing.T) {
	s := State{
		R: RVector{X: 7e6, Y: 0, Z: 0},
		V: VVector{X: 0, Y: 7545.6, Z: 0},
	}
	p := ToPolar(s)
	if math.Abs(p.R-7e6) > 1e-6 {
		t.Fatalf("polar R wrong: %v", p.R)
	}
	if math.Abs(p.VT-7545.6) > 1e-6 {
		t.Fatalf("polar VT wrong: %v", p.VT)
	}
	if math.Abs(p.VR) > 1e-6 {
		t.Fatalf("polar VR should be 0 at perigee: %v", p.VR)
	}
}

func TestPolarRoundTrip(t *testing.T) {
	s := State{
		R: RVector{X: 7e6, Y: 3e6, Z: 0},
		V: VVector{X: 1000, Y: 7000, Z: 0},
	}
	p := ToPolar(s)
	back := FromPolar(p)
	if math.Abs(back.R.X-s.R.X) > 1e-6 || math.Abs(back.R.Y-s.R.Y) > 1e-6 {
		t.Fatalf("polar round trip failed: %+v vs %+v", back.R, s.R)
	}
}

func TestPolarEccentricity(t *testing.T) {
	mu := 3.986004418e14
	s := State{
		R: RVector{X: 7e6, Y: 0, Z: 0},
		V: VVector{X: 0, Y: 9000, Z: 0},
	}
	p := ToPolar(s)
	e := p.Eccentricity(mu)
	if e <= 0 || e >= 1 {
		t.Fatalf("eccentricity out of range: %v", e)
	}
}

func TestPolarRadii(t *testing.T) {
	mu := 3.986004418e14
	s := State{
		R: RVector{X: 7e6, Y: 0, Z: 0},
		V: VVector{X: 0, Y: 9000, Z: 0},
	}
	p := ToPolar(s)
	rp, ra := Radii(p, mu)
	if rp <= 0 || ra <= rp {
		t.Fatalf("radii wrong: %v %v", rp, ra)
	}
}

func TestPolarSpecificEnergy(t *testing.T) {
	mu := 3.986004418e14
	p := PolarState{R: 7e6, VR: 0, VT: 7545.6}
	e := p.SpecificEnergy(mu)
	want := 7545.6*7545.6/2 - mu/7e6
	if math.Abs(e-want) > 1e-6 {
		t.Fatalf("energy want %v, got %v", want, e)
	}
}

func TestCheckPolarConsistency(t *testing.T) {
	s := State{
		R: RVector{X: 7e6, Y: 2e6, Z: 0},
		V: VVector{X: 500, Y: 7500, Z: 0},
	}
	if !CheckPolarConsistency(s, mu) {
		t.Fatal("polar consistency check failed")
	}
}

func TestElementsFromPolar(t *testing.T) {
	p := PolarState{R: 7e6, VR: 0, VT: 9000}
	el, err := elementsFromPolar(p, mu)
	if err != nil {
		t.Fatalf("elementsFromPolar: %v", err)
	}
	if el.E <= 0 {
		t.Fatalf("elliptic orbit should have e>0: %v", el.E)
	}
}
