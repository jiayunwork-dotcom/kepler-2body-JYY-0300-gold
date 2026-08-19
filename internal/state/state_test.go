package state

import (
	"math"
	"testing"

	"kepler-2body/internal/elements"
)

const mu = 3.986004418e14

func TestElementsToStateEquatorial(t *testing.T) {
	el, _ := elements.New(7e6, 0.01, 0, 0, 0, 0)
	st, err := FromElements(el, mu)
	if err != nil {
		t.Fatalf("FromElements: %v", err)
	}
	if math.Abs(st.NormR()-el.RadiusAtNu()) > 1e-6 {
		t.Fatalf("|r| want %v, got %v", el.RadiusAtNu(), st.NormR())
	}
	// circular-ish equatorial: r ~ (a, 0, 0) at nu=0
	if math.Abs(st.R.Y) > 1e-6 || math.Abs(st.R.Z) > 1e-6 {
		t.Fatalf("equatorial nu=0 r should lie on x axis: %+v", st.R)
	}
}

func TestStateToElementsRoundTrip(t *testing.T) {
	el, _ := elements.New(26560000, 0.7, 1.4, 2.2, 3.5, 1.0)
	st, err := FromElements(el, mu)
	if err != nil {
		t.Fatalf("FromElements: %v", err)
	}
	back, err := FromState(st, mu)
	if err != nil {
		t.Fatalf("FromState: %v", err)
	}
	if relErr(back.A, el.A) > 1e-9 {
		t.Fatalf("a mismatch: %v vs %v", back.A, el.A)
	}
	if relErr(back.E, el.E) > 1e-9 {
		t.Fatalf("e mismatch: %v vs %v", back.E, el.E)
	}
	if angleDiff(back.I, el.I) > 1e-9 {
		t.Fatalf("i mismatch: %v vs %v", back.I, el.I)
	}
	if angleDiff(back.Omega, el.Omega) > 1e-9 {
		t.Fatalf("omega mismatch: %v vs %v", back.Omega, el.Omega)
	}
	if angleDiff(back.W, el.W) > 1e-9 {
		t.Fatalf("w mismatch: %v vs %v", back.W, el.W)
	}
	if angleDiff(back.Nu, el.Nu) > 1e-9 {
		t.Fatalf("nu mismatch: %v vs %v", back.Nu, el.Nu)
	}
}

func TestVisVivaHolds(t *testing.T) {
	el, _ := elements.New(7e6, 0.3, 0.5, 0.8, 0.4, 1.2)
	st, err := FromElements(el, mu)
	if err != nil {
		t.Fatalf("FromElements: %v", err)
	}
	lhs := st.NormV()*st.NormV()/2 - mu/st.NormR()
	rhs := -mu / (2 * el.A)
	if relErr(lhs, rhs) > 1e-9 {
		t.Fatalf("vis-viva violated: %v vs %v", lhs, rhs)
	}
}

func TestAngularMomentumConsistent(t *testing.T) {
	el, _ := elements.New(7e6, 0.3, 0.5, 0.8, 0.4, 1.2)
	st, _ := FromElements(el, mu)
	h := st.AngularMomentum().Norm()
	p := el.SemiLatusRectum()
	want := math.Sqrt(mu * p)
	if relErr(h, want) > 1e-9 {
		t.Fatalf("h=%v not sqrt(mu*p)=%v", h, want)
	}
}

func TestRotationsCompose(t *testing.T) {
	v := RVector{X: 1, Y: 0, Z: 0}
	// rotate by 2pi should return to start
	rot := RotateZ(RotateX(v, 2*math.Pi), 2*math.Pi)
	if math.Abs(rot.X-1) > 1e-12 || math.Abs(rot.Y) > 1e-12 || math.Abs(rot.Z) > 1e-12 {
		t.Fatalf("rotation round trip failed: %+v", rot)
	}
}

func TestStateSpecificEnergy(t *testing.T) {
	st := State{
		R: RVector{X: 7e6, Y: 0, Z: 0},
		V: VVector{X: 0, Y: 7545.6, Z: 0},
	}
	energy := st.SpecificEnergy(mu)
	want := 7545.6*7545.6/2 - mu/7e6
	if relErr(energy, want) > 1e-12 {
		t.Fatalf("energy want %v, got %v", want, energy)
	}
}

func relErr(a, b float64) float64 {
	den := math.Max(math.Abs(a), math.Abs(b))
	if den == 0 {
		return 0
	}
	return math.Abs(a-b) / den
}

func angleDiff(a, b float64) float64 {
	d := math.Abs(a - b)
	for d > math.Pi {
		d -= 2 * math.Pi
	}
	return math.Abs(d)
}
