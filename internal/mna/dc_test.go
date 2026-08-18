package mna

import (
	"math"
	"testing"

	"circuit-sim/internal/netlist"
)

func TestDCDividerHandCalc(t *testing.T) {
	nl := &netlist.Netlist{Ground: "0", Elements: []netlist.Element{
		{Name: "V1", Kind: netlist.VoltageSource, A: "n1", B: "0", Value: 10},
		{Name: "R1", Kind: netlist.Resistor, A: "n1", B: "n2", Value: 5000},
		{Name: "R2", Kind: netlist.Resistor, A: "n2", B: "0", Value: 5000},
	}}
	sol, err := SolveDC(nl)
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := sol.NodeVoltage("n1"); !ok || math.Abs(v-10) > 1e-9 {
		t.Fatalf("v(n1) = %v, want 10", v)
	}
	if v, ok := sol.NodeVoltage("n2"); !ok || math.Abs(v-5) > 1e-9 {
		t.Fatalf("v(n2) = %v, want 5", v)
	}
	if i, ok := sol.SourceCurrent("V1"); !ok || math.Abs(i+1e-3) > 1e-9 {
		t.Fatalf("i(V1) = %v, want -1e-3", i)
	}
}

func TestDCCurrentDivider(t *testing.T) {
	nl := &netlist.Netlist{Ground: "0", Elements: []netlist.Element{
		{Name: "I1", Kind: netlist.CurrentSource, A: "0", B: "n1", Value: 0.001},
		{Name: "R1", Kind: netlist.Resistor, A: "n1", B: "0", Value: 1000},
		{Name: "R2", Kind: netlist.Resistor, A: "n1", B: "0", Value: 1000},
	}}
	sol, err := SolveDC(nl)
	if err != nil {
		t.Fatal(err)
	}
	v, ok := sol.NodeVoltage("n1")
	if !ok {
		t.Fatal("missing node n1")
	}
	want := 0.5
	if math.Abs(v-want) > 1e-9 {
		t.Fatalf("v(n1) = %v, want %v", v, want)
	}
}

func TestCapacitorParallelNoEffect(t *testing.T) {
	base := &netlist.Netlist{Ground: "0", Elements: []netlist.Element{
		{Name: "V1", Kind: netlist.VoltageSource, A: "n1", B: "0", Value: 5},
		{Name: "R1", Kind: netlist.Resistor, A: "n1", B: "n2", Value: 1000},
		{Name: "R2", Kind: netlist.Resistor, A: "n2", B: "0", Value: 1000},
	}}
	withCap := &netlist.Netlist{Ground: "0", Elements: append([]netlist.Element{
		{Name: "C1", Kind: netlist.Capacitor, A: "n2", B: "0", Value: 1e-6, IC: 0},
	}, base.Elements...)}
	solBase, err := SolveDC(base)
	if err != nil {
		t.Fatal(err)
	}
	solCap, err := SolveDC(withCap)
	if err != nil {
		t.Fatal(err)
	}
	vBase, _ := solBase.NodeVoltage("n2")
	vCap, _ := solCap.NodeVoltage("n2")
	if math.Abs(vBase-2.5) > 1e-9 || math.Abs(vCap-vBase) > 1e-9 {
		t.Fatalf("capacitor must be open in DC: base %v cap %v", vBase, vCap)
	}
}

func TestInductorShortInDC(t *testing.T) {
	nl := &netlist.Netlist{Ground: "0", Elements: []netlist.Element{
		{Name: "V1", Kind: netlist.VoltageSource, A: "n1", B: "0", Value: 5},
		{Name: "R1", Kind: netlist.Resistor, A: "n1", B: "n2", Value: 1000},
		{Name: "L1", Kind: netlist.Inductor, A: "n2", B: "0", Value: 1e-3},
	}}
	sol, err := SolveDC(nl)
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := sol.NodeVoltage("n2"); !ok || math.Abs(v) > 1e-9 {
		t.Fatalf("inductor must be short in DC: v(n2) = %v", v)
	}
	if i, ok := sol.SourceCurrent("L1"); !ok || math.Abs(i-5e-3) > 1e-9 {
		t.Fatalf("i(L1) = %v, want 5e-3", i)
	}
}
