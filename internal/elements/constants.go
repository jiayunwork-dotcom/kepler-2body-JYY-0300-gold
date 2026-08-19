package elements

import "math"

type Constants struct {
	MuEarth float64
	MuSun   float64
	REarth  float64
	RSun    float64
}

func EarthConstants() Constants {
	return Constants{
		MuEarth: 3.986004418e14,
		MuSun:   1.32712440018e20,
		REarth:  6.371e6,
		RSun:    6.957e8,
	}
}

func (c Constants) CircularSpeedAt(altitude float64) float64 {
	r := c.REarth + altitude
	return math.Sqrt(c.MuEarth / r)
}

func (c Constants) PeriodAt(altitude float64) float64 {
	r := c.REarth + altitude
	return 2 * math.Pi * math.Sqrt(r*r*r/c.MuEarth)
}

func (c Constants) GeostationaryRadius() float64 {
	period := 86164.09
	return math.Cbrt(c.MuEarth * period * period / (4 * math.Pi * math.Pi))
}

func (c Constants) SunSynchronousInclination(a float64) float64 {
	// J2 regression ~0.9856 deg/day for a near-polar orbit
	// simplified: i ~ 98.6 deg for typical SSO
	_ = a
	return 98.6 * math.Pi / 180
}

func (c Constants) EscapeFromSurface() float64 {
	return math.Sqrt(2 * c.MuEarth / c.REarth)
}

func (c Constants) DeltaVToLEO() float64 {
	// rough: ~9.4 km/s including gravity and drag losses
	return 9400
}

func (c Constants) CheckAltitude(alt float64) bool {
	return alt > 0 && alt < 1e9
}

func (c Constants) OrbitalSpeedAt(altitude float64) float64 {
	return c.CircularSpeedAt(altitude)
}

func (c Constants) SpecificOrbitalEnergy(altitude float64) float64 {
	r := c.REarth + altitude
	return -c.MuEarth / (2 * r)
}

func (c Constants) SphereOfInfluence(semiMajor float64) float64 {
	// SOI of Earth relative to Sun
	return semiMajor * math.Pow(c.MuEarth/c.MuSun, 0.4)
}

func PeriodFromSemiMajor(a, mu float64) float64 {
	return 2 * math.Pi * math.Sqrt(a*a*a/mu)
}

func SemiMajorFromPeriod(period, mu float64) float64 {
	return math.Cbrt(mu * period * period / (4 * math.Pi * math.Pi))
}

func GravityAtAltitude(altitude float64) float64 {
	r := 6.371e6 + altitude
	return 3.986004418e14 / (r * r)
}

func WeightAtAltitude(mass, altitude float64) float64 {
	return mass * GravityAtAltitude(altitude)
}
