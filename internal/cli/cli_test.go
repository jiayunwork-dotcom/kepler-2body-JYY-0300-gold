package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunPropagateLeo(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := RunPropagate([]string{"../../example/leo.json"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit=%d stderr=%s", code, errBuf.String())
	}
	for _, want := range []string{"eccentric_anomaly", "true_anomaly", "period", "specific_energy"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("output missing %q: %s", want, out.String())
		}
	}
}

func TestRunPropagateRV(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := RunPropagate([]string{"-f", "../../example/rv.json"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit=%d stderr=%s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "vis_viva") {
		t.Fatalf("missing vis-viva check:\n%s", out.String())
	}
}

func TestRunPropagateStdin(t *testing.T) {
	input := `{"elements":{"a":7000000,"e":0.01,"i":0.9,"omega":0.5,"w":0.2,"nu":0.3},"mean_anomaly":0.3}`
	old := stdinOverride
	stdinOverride = strings.NewReader(input)
	defer func() { stdinOverride = old }()

	var out, errBuf bytes.Buffer
	code := RunPropagate([]string{}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit=%d stderr=%s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "period") {
		t.Fatalf("missing period:\n%s", out.String())
	}
}

func TestRunPropagateRejectsParabolic(t *testing.T) {
	input := `{"elements":{"a":7000000,"e":1.0,"i":0,"omega":0,"w":0,"nu":0}}`
	old := stdinOverride
	stdinOverride = strings.NewReader(input)
	defer func() { stdinOverride = old }()

	var out, errBuf bytes.Buffer
	code := RunPropagate([]string{}, &out, &errBuf)
	if code == 0 {
		t.Fatal("e=1 should exit non-zero")
	}
	if !strings.Contains(errBuf.String(), "orbit type") {
		t.Fatalf("stderr should mention orbit type, got %q", errBuf.String())
	}
}

func TestRunPropagateRejectsNegativeA(t *testing.T) {
	input := `{"elements":{"a":-7000000,"e":0.01,"i":0,"omega":0,"w":0,"nu":0}}`
	old := stdinOverride
	stdinOverride = strings.NewReader(input)
	defer func() { stdinOverride = old }()

	var out, errBuf bytes.Buffer
	code := RunPropagate([]string{}, &out, &errBuf)
	if code == 0 {
		t.Fatal("a<0 should exit non-zero")
	}
}

func TestRunPropagateNoState(t *testing.T) {
	input := `{"mean_anomaly":0.5}`
	old := stdinOverride
	stdinOverride = strings.NewReader(input)
	defer func() { stdinOverride = old }()

	var out, errBuf bytes.Buffer
	code := RunPropagate([]string{}, &out, &errBuf)
	if code == 0 {
		t.Fatal("no elements/rv should exit non-zero")
	}
}

func TestRunPropagateUnknownFile(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := RunPropagate([]string{"-f", "../../example/nope.json"}, &out, &errBuf)
	if code == 0 {
		t.Fatal("missing file should exit non-zero")
	}
}
