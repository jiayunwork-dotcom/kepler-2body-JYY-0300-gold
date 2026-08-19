package orbit

import (
	"math"

	"kepler-2body/internal/elements"
	"kepler-2body/internal/state"
)

type GroundTrack struct {
	Latitude  float64
	Longitude float64
}

func GroundTrackPoint(r state.RVector) GroundTrack {
	lat := math.Atan2(r.Z, math.Sqrt(r.X*r.X+r.Y*r.Y))
	lon := math.Atan2(r.Y, r.X)
	return GroundTrack{Latitude: lat, Longitude: lon}
}

func LongitudeOfAscendingNode(el elements.Elements) float64 {
	return el.Omega
}

func ArgumentOfLatitudeAtNu(el elements.Elements, nu float64) float64 {
	return el.W + nu
}

func LatitudeAtNu(el elements.Elements, nu float64) float64 {
	u := ArgumentOfLatitudeAtNu(el, nu)
	return math.Asin(clampF(math.Sin(el.I) * math.Sin(u)))
}

func InclinationFromLatitude(lat, u float64) float64 {
	if math.Sin(u) == 0 {
		return 0
	}
	sinI := math.Sin(lat) / math.Sin(u)
	return math.Asin(clampF(sinI))
}

func clampF(v float64) float64 {
	if v > 1 {
		return 1
	}
	if v < -1 {
		return -1
	}
	return v
}

func GroundSpeed(r state.State) float64 {
	lat := GroundTrackPoint(r.R).Latitude
	cosLat := math.Cos(lat)
	if cosLat == 0 {
		return 0
	}
	lon := GroundTrackPoint(r.R).Longitude
	_ = lon
	return r.NormV() * cosLat
}

func OrbitAltitude(r state.State, planetRadius float64) float64 {
	return r.NormR() - planetRadius
}

func AscendingNodeCrossing(el elements.Elements, nu float64) bool {
	// crosses node when argument of latitude is 0 or pi
	u := ArgumentOfLatitudeAtNu(el, nu)
	return math.Abs(math.Sin(u)) < 1e-9
}

func PerigeePass(el elements.Elements, nu float64) bool {
	return math.Abs(math.Sin(nu)) < 1e-9
}

func ShadowFraction(el elements.Elements, planetRadius, mu float64) float64 {
	// fraction of orbit in planet shadow (cylindrical approx)
	if el.Perigee() >= planetRadius {
		return 0
	}
	theta := math.Acos(planetRadius / el.A)
	return theta / math.Pi
}

func LocalSolarTime(el elements.Elements, nu float64) float64 {
	u := ArgumentOfLatitudeAtNu(el, nu)
	return 12 + 12*u/math.Pi
}

func BetaAngle(el elements.Elements, sunRAAN float64) float64 {
	return math.Asin(clampF(math.Sin(el.I) * math.Sin(el.Omega-sunRAAN)))
}

func EclipseFraction(betaAngle, r, planetRadius float64) float64 {
	if r <= planetRadius {
		return 1
	}
	// simple umbra fraction approximation
	sinBeta := math.Abs(math.Sin(betaAngle))
	cosFactor := math.Sqrt(math.Max(1-math.Pow(planetRadius/r, 2), 0))
	return cosFactor * math.Max(sinBeta, 0.5) / 1.0
}
