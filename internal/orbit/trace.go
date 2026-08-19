package orbit

import (
	"math"

	"kepler-2body/internal/elements"
)

type Chain struct {
	Points []stateForChain
}

type stateForChain struct {
	T float64
	R float64
	Nu float64
}

func TraceOrbit(el elements.Elements, mu, duration, dt float64) Chain {
	chain := Chain{}
	n := el.MeanMotion(mu)
	for t := 0.0; t < duration; t += dt {
		m := n * t
		an, err := elements.Anomalies(el, m)
		if err != nil {
			continue
		}
		r := el.RadiusAtNuAt(an.Nu)
		chain.Points = append(chain.Points, stateForChain{T: t, R: r, Nu: an.Nu})
	}
	return chain
}

func (c Chain) Length() int {
	return len(c.Points)
}

func (c Chain) RadiusExtrema() (float64, float64) {
	if len(c.Points) == 0 {
		return 0, 0
	}
	min := c.Points[0].R
	max := c.Points[0].R
	for _, p := range c.Points {
		if p.R < min {
			min = p.R
		}
		if p.R > max {
			max = p.R
		}
	}
	return min, max
}

func (c Chain) CrossesXAxis() int {
	count := 0
	prev := c.Points[0].Nu
	for i := 1; i < len(c.Points); i++ {
		cur := c.Points[i].Nu
		// nu in (-pi, pi]: crossings at nu=0 and at the pi/-pi seam
		if (prev < 0 && cur >= 0) || (prev >= 0 && cur < 0) {
			count++
		}
		prev = cur
	}
	return count
}

func (c Chain) AverageRadius() float64 {
	if len(c.Points) == 0 {
		return 0
	}
	sum := 0.0
	for _, p := range c.Points {
		sum += p.R
	}
	return sum / float64(len(c.Points))
}

func (c Chain) RadiusAt(t float64) (float64, bool) {
	for _, p := range c.Points {
		if math.Abs(p.T-t) < 1e-6 {
			return p.R, true
		}
	}
	return 0, false
}

func EnergyAlongChain(el elements.Elements, mu float64) bool {
	if len(el2Elements(el)) == 0 {
		return false
	}
	return elements.EnergyConservation(el, mu)
}

func el2Elements(el elements.Elements) []float64 {
	return []float64{el.A, el.E, el.I, el.Omega, el.W, el.Nu}
}

func PeriodChain(el elements.Elements, mu float64) float64 {
	return el.Period(mu)
}

func RadiusMonotonic(el elements.Elements, mu, duration, dt float64) bool {
	chain := TraceOrbit(el, mu, duration, dt)
	prev := math.Inf(1)
	for _, p := range chain.Points {
		if p.R > prev {
			return false
		}
		prev = p.R
	}
	return true
}
