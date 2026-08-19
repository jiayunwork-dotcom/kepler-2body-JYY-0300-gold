package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"kepler-2body/internal/elements"
)

type Input struct {
	Elements *elementInput `json:"elements,omitempty"`
	RV       *rvInput      `json:"rv,omitempty"`
	MeanAnomaly float64    `json:"mean_anomaly,omitempty"`
	Mu       float64       `json:"mu,omitempty"`
}

type elementInput struct {
	A     float64 `json:"a"`
	E     float64 `json:"e"`
	I     float64 `json:"i"`
	Omega float64 `json:"omega"`
	W     float64 `json:"w"`
	Nu    float64 `json:"nu"`
}

type rvInput struct {
	Rx float64 `json:"rx"`
	Ry float64 `json:"ry"`
	Rz float64 `json:"rz"`
	Vx float64 `json:"vx"`
	Vy float64 `json:"vy"`
	Vz float64 `json:"vz"`
}

var (
	ErrEmptyInput   = errors.New("cli: empty input")
	ErrInvalidJSON  = errors.New("cli: invalid json")
	ErrNoState      = errors.New("cli: need elements or rv")
)

var stdinOverride io.Reader

func ParseInput(r io.Reader) (Input, error) {
	var in Input
	dec := json.NewDecoder(r)
	if err := dec.Decode(&in); err != nil {
		if err == io.EOF {
			return in, ErrEmptyInput
		}
		return in, fmt.Errorf("%w: %v", ErrInvalidJSON, err)
	}
	return in, nil
}

func ReadFile(path string) (Input, error) {
	f, err := os.Open(path)
	if err != nil {
		return Input{}, err
	}
	defer f.Close()
	return ParseInput(f)
}

func ReadStdin() (Input, error) {
	if stdinOverride != nil {
		return ParseInput(stdinOverride)
	}
	return ParseInput(os.Stdin)
}

func (in Input) Validate() error {
	if in.Elements == nil && in.RV == nil {
		return ErrNoState
	}
	return nil
}

func (in Input) ToElements() (elements.Elements, error) {
	if in.Elements == nil {
		return elements.Elements{}, ErrNoState
	}
	return elements.New(in.Elements.A, in.Elements.E, in.Elements.I,
		in.Elements.Omega, in.Elements.W, in.Elements.Nu)
}

func (in Input) ToRV() (rvInput, bool) {
	if in.RV == nil {
		return rvInput{}, false
	}
	return *in.RV, true
}

func (in Input) MuOrDefault(def float64) float64 {
	if in.Mu > 0 {
		return in.Mu
	}
	return def
}
