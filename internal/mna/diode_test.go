package mna

import (
	"math"
	"testing"

	"circuit-sim/internal/netlist"
)

func TestDiodeNewtonConverges(t *testing.T) {
	nl := &netlist.Netlist{Ground: "0", Elements: []netlist.Element{
		{Name: "V1", Kind: netlist.VoltageSource, A: "n1", B: "0", Value: 5},
		{Name: "R1", Kind: netlist.Resistor, A: "n1", B: "n2", Value: 1000},
		{Name: "D1", Kind: netlist.Diode, A: "n2", B: "0", IS: 1e-12},
	}}
	sol, err := SolveDC(nl)
	if err != nil {
		t.Fatal(err)
	}
	v, ok := sol.NodeVoltage("n2")
	if !ok {
		t.Fatal("missing node n2")
	}
	if v < 0.4 || v > 0.9 {
		t.Fatalf("diode clamp voltage %v out of range", v)
	}
	if sol.Iterations < 2 {
		t.Fatalf("expected multiple newton iterations, got %d", sol.Iterations)
	}
}

func TestDiodeReverseBias(t *testing.T) {
	nl := &netlist.Netlist{Ground: "0", Elements: []netlist.Element{
		{Name: "V1", Kind: netlist.VoltageSource, A: "n1", B: "0", Value: -5},
		{Name: "R1", Kind: netlist.Resistor, A: "n1", B: "n2", Value: 1000},
		{Name: "D1", Kind: netlist.Diode, A: "n2", B: "0", IS: 1e-12},
	}}
	sol, err := SolveDC(nl)
	if err != nil {
		t.Fatal(err)
	}
	v, ok := sol.NodeVoltage("n2")
	if !ok {
		t.Fatal("missing node n2")
	}
	if v > -4 {
		t.Fatalf("reverse biased diode should block, v(n2) = %v", v)
	}
}

func TestDiodeSeriesConductanceGrows(t *testing.T) {
	d := DefaultDiode()
	low := d.Conductance(0.2)
	high := d.Conductance(0.6)
	if !(high > low*1e4) {
		t.Fatalf("conductance should grow exponentially: %v -> %v", low, high)
	}
}

func TestDiodeCurrentClampNoInf(t *testing.T) {
	d := DefaultDiode()
	v := d.Current(200)
	if math.IsInf(v, 1) || math.IsNaN(v) {
		t.Fatalf("current overflow at large forward bias: %v", v)
	}
	if v <= 0 {
		t.Fatalf("forward current must be positive: %v", v)
	}
}
