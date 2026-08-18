package transient

import (
	"math"
	"testing"

	"circuit-sim/internal/netlist"
)

func rcNetlist(ic float64) *netlist.Netlist {
	return &netlist.Netlist{Ground: "0", Elements: []netlist.Element{
		{Name: "V1", Kind: netlist.VoltageSource, A: "n1", B: "0", Value: 5},
		{Name: "R1", Kind: netlist.Resistor, A: "n1", B: "n2", Value: 1000},
		{Name: "C1", Kind: netlist.Capacitor, A: "n2", B: "0", Value: 1e-4, IC: ic},
	}}
}

func TestRCFirstPointMatchesIC(t *testing.T) {
	ic := 2.0
	res, err := Run(rcNetlist(ic), 1e-6, 1e-5)
	if err != nil {
		t.Fatal(err)
	}
	vals, ok := res.Series("n2")
	if !ok {
		t.Fatal("missing series n2")
	}
	first := vals[0]
	if math.Abs(first-ic) > 0.01 {
		t.Fatalf("first transient point %v must match capacitor initial voltage %v", first, ic)
	}
}

func TestRCChargingSettlesToSource(t *testing.T) {
	res, err := Run(rcNetlist(0), 1e-3, 2.0)
	if err != nil {
		t.Fatal(err)
	}
	vals, ok := res.Series("n2")
	if !ok {
		t.Fatal("missing series n2")
	}
	last := vals[len(vals)-1]
	if math.Abs(last-5) > 0.05 {
		t.Fatalf("RC charging must settle near source 5 V, got %v", last)
	}
	if len(res.T) != len(vals) {
		t.Fatalf("time axis and values must align: %d vs %d", len(res.T), len(vals))
	}
}

func TestRLInductorStepResponse(t *testing.T) {
	nl := &netlist.Netlist{Ground: "0", Elements: []netlist.Element{
		{Name: "V1", Kind: netlist.VoltageSource, A: "n1", B: "0", Value: 5},
		{Name: "R1", Kind: netlist.Resistor, A: "n1", B: "n2", Value: 1},
		{Name: "L1", Kind: netlist.Inductor, A: "n2", B: "0", Value: 1e-3},
	}}
	res, err := Run(nl, 1e-4, 0.02)
	if err != nil {
		t.Fatal(err)
	}
	vals, _ := res.Series("n2")
	if vals[0] < 3 {
		t.Fatalf("first RL point %v should be near source 5 V", vals[0])
	}
	if math.Abs(vals[len(vals)-1]) > 0.2 {
		t.Fatalf("inductor shorted at steady state, v(n2) should be ~0, got %v", vals[len(vals)-1])
	}
}

func TestDiodeTransientClamp(t *testing.T) {
	nl := &netlist.Netlist{Ground: "0", Elements: []netlist.Element{
		{Name: "V1", Kind: netlist.VoltageSource, A: "n1", B: "0", Value: 5},
		{Name: "R1", Kind: netlist.Resistor, A: "n1", B: "n2", Value: 1000},
		{Name: "D1", Kind: netlist.Diode, A: "n2", B: "0", IS: 1e-12},
	}}
	res, err := Run(nl, 1e-4, 0.01)
	if err != nil {
		t.Fatal(err)
	}
	vals, _ := res.Series("n2")
	last := vals[len(vals)-1]
	if last < 0.4 || last > 0.9 {
		t.Fatalf("diode transient clamp %v out of range", last)
	}
}

func TestTransientLimits(t *testing.T) {
	nl := rcNetlist(0)
	if _, err := Run(nl, 0, 1.0); err == nil {
		t.Fatal("expected error for dt <= 0")
	}
	if _, err := Run(nl, -1e-3, 1.0); err == nil {
		t.Fatal("expected error for negative dt")
	}
	if _, err := Run(nl, 2.0, 1.0); err == nil {
		t.Fatal("expected error for tstop < dt")
	}
	if _, err := Run(nl, 1e-4, 3.0); err == nil {
		t.Fatal("expected error for step count beyond limit")
	}
	if _, err := Run(nl, 1e-3, 0.01); err != nil {
		t.Fatalf("valid run must succeed: %v", err)
	}
}

func TestRCChargingTimeConstant(t *testing.T) {
	res, err := Run(rcNetlist(0), 1e-3, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	tau, ok := EstimateTimeConstant(res, "n2")
	if !ok {
		t.Fatal("failed to estimate time constant")
	}
	want := 0.1
	if math.Abs(tau-want)/want > 0.05 {
		t.Fatalf("estimated tau %v deviates from RC product %v", tau, want)
	}
}

func TestTransientMonotoneTimeAxis(t *testing.T) {
	res, err := Run(rcNetlist(0), 1e-3, 0.02)
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i < len(res.T); i++ {
		if res.T[i] <= res.T[i-1] {
			t.Fatalf("time axis must be increasing at %d: %v <= %v", i, res.T[i], res.T[i-1])
		}
	}
}
