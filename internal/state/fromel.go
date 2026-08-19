package state

import "kepler-2body/internal/elements"

func dropTrueAnomaly(el elements.Elements) elements.Elements {
	out := el
	out.Nu = 0
	return out
}

func FromElementsShifted(el elements.Elements, mu float64) (State, error) {
	return FromElements(dropTrueAnomaly(el), mu)
}
