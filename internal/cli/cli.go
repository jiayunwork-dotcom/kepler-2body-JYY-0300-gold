package cli

import (
	"fmt"
	"io"

	"kepler-2body/internal/orbit"
	"kepler-2body/internal/state"
)

const EarthMu = 3.986004418e14

func RunPropagate(args []string, stdout, stderr io.Writer) int {
	var path string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-f", "--file":
			if i+1 < len(args) {
				i++
				path = args[i]
			}
		case "-h", "--help":
			fmt.Fprintln(stdout, usage)
			return 0
		default:
			if path == "" {
				path = args[i]
			}
		}
	}
	var in Input
	var err error
	if path != "" {
		in, err = ReadFile(path)
	} else {
		in, err = ReadStdin()
	}
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if err := in.Validate(); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	mu := in.MuOrDefault(EarthMu)

	if in.RV != nil {
		st := state.State{
			R: state.RVector{X: in.RV.Rx, Y: in.RV.Ry, Z: in.RV.Rz},
			V: state.VVector{X: in.RV.Vx, Y: in.RV.Vy, Z: in.RV.Vz},
		}
		res, err := orbit.PropagateState(st, mu)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		writeResult(stdout, res, mu)
		return 0
	}

	el, err := in.ToElements()
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	res, err := orbit.Propagate(el, in.MeanAnomaly, mu)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	writeResult(stdout, res, mu)
	return 0
}

func writeResult(w io.Writer, res orbit.Result, mu float64) {
	fmt.Fprintf(w, "eccentric_anomaly E  %.10f rad\n", res.Anomalies.E)
	fmt.Fprintf(w, "true_anomaly nu     %.10f rad\n", res.Anomalies.Nu)
	fmt.Fprintf(w, "radius |r|          %.6f m\n", res.State.NormR())
	fmt.Fprintf(w, "speed |v|           %.6f m/s\n", res.State.NormV())
	fmt.Fprintf(w, "r                   (%.3f, %.3f, %.3f) m\n",
		res.State.R.X, res.State.R.Y, res.State.R.Z)
	fmt.Fprintf(w, "v                   (%.6f, %.6f, %.6f) m/s\n",
		res.State.V.X, res.State.V.Y, res.State.V.Z)
	fmt.Fprintf(w, "period              %.6f s\n", res.Period)
	fmt.Fprintf(w, "specific_energy     %.6f J/kg\n", res.Energy)
	if orbit.VivisCheck(res.State, mu) {
		fmt.Fprintf(w, "vis_viva            consistent\n")
	}
}

const usage = `usage: kepler-2body propagate [-f <file>]

propagate a two-body orbit from elements or a state vector.
elements: a, e, i, omega, w, nu (+ optional mean_anomaly, mu)
rv: rx, ry, rz, vx, vy, vz (+ optional mu)
prints E, nu, r, v, period and specific energy.`
