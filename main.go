package main

import (
	"fmt"
	"os"

	"kepler-2body/internal/cli"
)

const usage = `kepler-2body — two-body orbital elements / state vector converter

usage:
  kepler-2body propagate [flags] [file]
    solve Kepler's equation, convert elements <-> rv, print orbit summary

flags:
  -f, --file <path>   read JSON from a file (default: stdin)
  -h, --help          show this help

input JSON (elements):
  { "elements": { "a": 7000000, "e": 0.01, "i": 0.9, "omega": 0.5,
                  "w": 0.2, "nu": 0.3 },
    "mean_anomaly": 0.3, "mu": 3.986004418e14 }

input JSON (state vector):
  { "rv": { "rx": ..., "ry": ..., "rz": ...,
            "vx": ..., "vy": ..., "vz": ... }, "mu": 3.986004418e14 }

prints E, nu, r, v, period and specific energy.

examples:
  kepler-2body propagate example/leo.json
  kepler-2body propagate example/inclined.json
  cat example/leo.json | kepler-2body propagate`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	cmd, args := os.Args[1], os.Args[2:]
	switch cmd {
	case "propagate":
		os.Exit(cli.RunPropagate(args, os.Stdout, os.Stderr))
	case "-h", "--help", "help":
		fmt.Println(usage)
		os.Exit(0)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s\n", cmd, usage)
		os.Exit(2)
	}
}
