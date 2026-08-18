package mna

import (
	"testing"

	"circuit-sim/internal/netlist"
)

func TestDCSingularCurrentOnlyNode(t *testing.T) {
	nl := &netlist.Netlist{Ground: "0", Elements: []netlist.Element{
		{Name: "I1", Kind: netlist.CurrentSource, A: "n1", B: "0", Value: 1},
	}}
	_, err := SolveDC(nl)
	if err == nil {
		t.Fatal("expected singular error for current-only node")
	}
	if _, ok := err.(*SingularError); !ok {
		t.Fatalf("expected SingularError, got %T: %v", err, err)
	}
}

func TestDCSingularCapacitorBlockedNode(t *testing.T) {
	nl := &netlist.Netlist{Ground: "0", Elements: []netlist.Element{
		{Name: "V1", Kind: netlist.VoltageSource, A: "n1", B: "0", Value: 5},
		{Name: "R1", Kind: netlist.Resistor, A: "n1", B: "n2", Value: 1000},
		{Name: "C1", Kind: netlist.Capacitor, A: "n2", B: "n3", Value: 1e-6},
	}}
	_, err := SolveDC(nl)
	if err == nil {
		t.Fatal("node isolated by an open capacitor must be singular in DC")
	}
	if _, ok := err.(*SingularError); !ok {
		t.Fatalf("expected SingularError, got %T: %v", err, err)
	}
}

func TestDCRejectsVoltageLoop(t *testing.T) {
	nl := &netlist.Netlist{Ground: "0", Elements: []netlist.Element{
		{Name: "V1", Kind: netlist.VoltageSource, A: "n1", B: "0", Value: 5},
		{Name: "V2", Kind: netlist.VoltageSource, A: "n1", B: "0", Value: 3},
		{Name: "R1", Kind: netlist.Resistor, A: "n1", B: "0", Value: 100},
	}}
	_, err := SolveDC(nl)
	if err == nil {
		t.Fatal("expected error for voltage source loop")
	}
	if !netlist.IsError(err, netlist.ErrVoltageLoop) {
		t.Fatalf("expected voltage loop error, got %T: %v", err, err)
	}
}

func TestDiagnoseSingularListsLowDegreeNodes(t *testing.T) {
	nl := &netlist.Netlist{Ground: "0", Elements: []netlist.Element{
		{Name: "V1", Kind: netlist.VoltageSource, A: "n1", B: "0", Value: 5},
		{Name: "R1", Kind: netlist.Resistor, A: "n1", B: "n2", Value: 1000},
		{Name: "C1", Kind: netlist.Capacitor, A: "n2", B: "n3", Value: 1e-6},
	}}
	idx, err := netlist.Prepare(nl)
	if err != nil {
		t.Fatal(err)
	}
	msg := DiagnoseSingular(idx)
	if len(msg) == 0 {
		t.Fatal("expected a diagnosis message")
	}
}
