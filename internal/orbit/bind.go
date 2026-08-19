package orbit

import (
	"kepler-2body/internal/elements"
	"kepler-2body/internal/state"
)

func bindState(work elements.Elements, mu float64) (state.State, error) {
	return state.FromElementsShifted(work, mu)
}
