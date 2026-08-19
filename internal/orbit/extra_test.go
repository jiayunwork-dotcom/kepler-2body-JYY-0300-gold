package orbit

import (
	"math"
	"testing"

	"kepler-2body/internal/elements"
	"kepler-2body/internal/state"
)

func stateForTest() state.State {
	st, _ := state.FromElements(mustEl(), mu)
	return st
}

func mustEl() elements.Elements {
	el, err := elements.New(7e6, 0.01, 1.0, 1.5, 0.2, 0.3)
	if err != nil {
		panic(err)
	}
	return el
}

func TestPlaneChange(t *testing.T) {
	dv := PlaneChangeDeltaV(7545, 0.5, 0.8)
	if dv <= 0 {
		t.Fatalf("plane change delta-v should be positive: %v", dv)
	}
}

func TestCircularize(t *testing.T) {
	dv := CircularizeDeltaV(7e6, mu, 0.1)
	if dv <= 0 {
		t.Fatalf("circularize delta-v should be positive: %v", dv)
	}
}

func TestBiElliptic(t *testing.T) {
	dv := BiEllipticDeltaV(7e6, 4.2e7, 1e8, mu)
	if dv <= 0 {
		t.Fatalf("bi-elliptic delta-v should be positive: %v", dv)
	}
}

func TestFuelMass(t *testing.T) {
	m := FuelMass(1000, 300, 9.81, 1000)
	if m <= 0 || m >= 1000 {
		t.Fatalf("fuel mass out of range: %v", m)
	}
}

func TestTimeToApogee(t *testing.T) {
	el, _ := elements.New(26560000, 0.7, 0, 0, 0, 0)
	tAp := TimeToApogee(el, mu)
	if tAp <= 0 {
		t.Fatalf("time to apogee should be positive: %v", tAp)
	}
	if tAp >= el.Period(mu) {
		t.Fatalf("time to apogee should be less than period: %v", tAp)
	}
}

func TestSynodicPeriod(t *testing.T) {
	s := SynodicPeriod(90*60, 100*60)
	if s <= 0 {
		t.Fatalf("synodic period should be positive: %v", s)
	}
}

func TestGroundTrackPoint(t *testing.T) {
	p := GroundTrackPoint(stateForTest().R)
	if math.IsNaN(p.Latitude) || math.IsNaN(p.Longitude) {
		t.Fatalf("ground track NaN: %+v", p)
	}
}

func TestGroundSpeed(t *testing.T) {
	s := GroundSpeed(stateForTest())
	if s < 0 {
		t.Fatalf("ground speed should be non-negative: %v", s)
	}
}

func TestBetaAngle(t *testing.T) {
	el, _ := elements.New(7e6, 0.01, 1.0, 1.5, 0.2, 0.3)
	b := BetaAngle(el, 0.5)
	if math.IsNaN(b) {
		t.Fatal("beta angle NaN")
	}
}

func TestShadowFraction(t *testing.T) {
	el, _ := elements.New(7e6, 0.01, 1.0, 1.5, 0.2, 0.3)
	f := ShadowFraction(el, 6.371e6, mu)
	if f < 0 || f > 1 {
		t.Fatalf("shadow fraction out of range: %v", f)
	}
}

func TestLocalSolarTime(t *testing.T) {
	el, _ := elements.New(7e6, 0.01, 1.0, 1.5, 0.2, 0.3)
	st := LocalSolarTime(el, 1.0)
	if st < 0 || st > 24 {
		t.Fatalf("solar time out of range: %v", st)
	}
}
