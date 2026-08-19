package elements

import (
	"math"
)

type Conic struct {
	A  float64
	E  float64
	P  float64
}

func (c Conic) Type() string {
	switch {
	case math.Abs(c.E) < 1e-12:
		return "circle"
	case c.E < 1:
		return "ellipse"
	case math.Abs(c.E-1) < 1e-12:
		return "parabola"
	default:
		return "hyperbola"
	}
}

func (c Conic) Supported() bool {
	return c.E >= 0 && c.E < 1
}

func (c Conic) Pericenter() float64 {
	if c.E < 1 {
		return c.P / (1 + c.E)
	}
	return c.P / 2
}

func (c Conic) Apocenter() float64 {
	if c.E >= 1 {
		return math.Inf(1)
	}
	return c.P / (1 - c.E)
}

func (c Conic) RadiusAt(nu float64) float64 {
	den := 1 + c.E*math.Cos(nu)
	if den <= 0 {
		return math.Inf(1)
	}
	return c.P / den
}

func (c Conic) Validate() error {
	if c.E >= 1 {
		return ErrOrbitTypeUnsupported
	}
	if c.P <= 0 {
		return ErrNegativeSemiMajor
	}
	return nil
}

func (c Conic) SemiMajor() float64 {
	if math.Abs(c.E-1) < 1e-12 {
		return math.Inf(1)
	}
	return c.P / (1 - c.E*c.E)
}

func FromElements(el Elements) Conic {
	return Conic{A: el.A, E: el.E, P: el.SemiLatusRectum()}
}

func ToElements(c Conic) (Elements, error) {
	if err := c.Validate(); err != nil {
		return Elements{}, err
	}
	a := c.SemiMajor()
	return New(a, c.E, 0, 0, 0, 0)
}

func (c Conic) SameShape(o Conic) bool {
	return math.Abs(c.E-o.E) < 1e-12
}

func (c Conic) Scale(factor float64) Conic {
	return Conic{A: c.A * factor, E: c.E, P: c.P * factor}
}

func (c Conic) Mirror() Conic {
	return Conic{A: c.A, E: c.E, P: c.P}
}
