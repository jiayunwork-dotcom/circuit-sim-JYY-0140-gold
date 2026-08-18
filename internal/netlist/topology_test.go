package netlist

import "testing"

func TestVoltageLoopDetection(t *testing.T) {
	nl := mustParse(t, "V1 n1 0 5\nV2 n1 0 3\nR1 n1 0 100\n")
	_, err := Prepare(nl)
	if !IsError(err, ErrVoltageLoop) {
		t.Fatalf("expected voltage loop error, got %v", err)
	}
}

func TestVoltageLoopViaInductor(t *testing.T) {
	nl := mustParse(t, "V1 n1 0 5\nL1 n1 0 1e-3\nR1 n1 0 100\n")
	_, err := Prepare(nl)
	if !IsError(err, ErrVoltageLoop) {
		t.Fatalf("expected voltage loop error, got %v", err)
	}
}

func TestSeriesVoltageSourcesNoLoop(t *testing.T) {
	nl := mustParse(t, "V1 n1 n2 5\nV2 n2 0 3\nR1 n1 0 100\n")
	idx, err := Prepare(nl)
	if err != nil {
		t.Fatalf("prepare failed: %v", err)
	}
	if err := CheckVoltageLoops(idx); err != nil {
		t.Fatalf("series sources are not a loop, got %v", err)
	}
}

func TestFloatingNodeDetection(t *testing.T) {
	nl := mustParse(t, "V1 n1 0 5\nR1 n1 n2 1000\nR3 n9 n10 100\n")
	_, err := Prepare(nl)
	if !IsError(err, ErrFloatingNode) {
		t.Fatalf("expected floating node error, got %v", err)
	}
}

func TestNodeOrderGroundElimination(t *testing.T) {
	nl := mustParse(t, "V1 n1 gnd 5\nR1 n1 n2 1000\nR2 n2 0 2000\n")
	idx, err := Prepare(nl)
	if err != nil {
		t.Fatal(err)
	}
	nm := idx.NM
	if nm.ID("gnd") != 0 {
		t.Fatalf("gnd alias should map to 0, got %d", nm.ID("gnd"))
	}
	if nm.ID("0") != 0 {
		t.Fatalf("0 should map to 0, got %d", nm.ID("0"))
	}
	if nm.ID("n1") == 0 || nm.ID("n2") == 0 {
		t.Fatal("non-ground nodes must not use ground id")
	}
	if nm.NonGround() != 2 {
		t.Fatalf("expected 2 non-ground nodes, got %d", nm.NonGround())
	}
	if idx.NonGroundNodes() != 2 {
		t.Fatalf("indexed non-ground count mismatch")
	}
}
