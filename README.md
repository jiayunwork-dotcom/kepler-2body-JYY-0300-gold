# kepler-2body

Two-body orbital elements ↔ state vector converter. Given semi-major axis,
eccentricity and the classical elements (or a position/velocity vector), it
solves Kepler's equation, produces the eccentric and true anomalies, and
rotates the perifocal frame into the inertial frame to give `r` and `v`. The
reverse direction recovers `a` (via the vis-viva energy), the eccentricity
vector magnitude, inclination, RAAN, argument of perigee and true anomaly.

The vis-viva relation `|v|²/2 − μ/|r| = −μ/(2a)` and the angular momentum
`h = r×v` vs `p = h²/μ` are checked consistently, using the same `μ` for
Kepler iteration and state conversion. The radius from `r = a(1−e²)/(1+e cos ν)`
must equal the state-vector norm.

## Build

```bash
go build .
go test ./...
```

## Usage

```bash
go run . propagate example/leo.json
go run . propagate example/elliptic.json
go run . propagate example/rv.json
cat example/leo.json | go run . propagate
```

Input JSON (elements):

```json
{
  "elements": { "a": 7000000, "e": 0.01, "i": 0.9, "omega": 0.5, "w": 0.2, "nu": 0.3 },
  "mean_anomaly": 0.3,
  "mu": 3.986004418e14
}
```

or a state vector:

```json
{
  "rv": { "rx": 7000000, "ry": 0, "rz": 0, "vx": 0, "vy": 7545.6, "vz": 1000 },
  "mu": 3.986004418e14
}
```

`mu` defaults to Earth's gravitational parameter. Output lists E, nu, |r|, |v|,
the full r and v vectors, orbital period, specific energy, and a vis-viva
consistency flag.

## Validation

`a ≤ 0`, `e < 0` or `e ≥ 1` (parabolic/hyperbolic orbits are not supported in
this elliptic-only tool) and a Kepler iteration that fails to converge are
rejected with a message on stderr and a non-zero exit code.
