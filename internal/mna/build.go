package mna

import "circuit-sim/internal/netlist"

type Diode struct {
	Name        string
	ANode, BNode int
	Model       DiodeModel
}

type VRef struct {
	Name string
	Row  int
	A, B int
}

type System struct {
	A      *Matrix
	B      []float64
	N      int
	NV     int
	Diodes []Diode
	VRefs  []VRef
}

func (s *System) NodeVoltage(x []float64, node int) float64 {
	if node < 0 {
		return 0
	}
	return x[node]
}

func (s *System) BranchCurrent(x []float64, row int) float64 {
	return x[row]
}

func BuildLinear(idx *netlist.Indexed) (*System, error) {
	nv := idx.NonGroundNodes()
	nsrc := idx.Count(netlist.VoltageSource) + idx.Count(netlist.Inductor)
	total := nv + nsrc
	sys := &System{
		A:    NewMatrix(total),
		B:    make([]float64, total),
		N:    total,
		NV:   nv,
		VRefs: make([]VRef, 0, nsrc),
	}
	branch := nv
	for _, el := range idx.Elements {
		switch el.Kind {
		case netlist.Resistor:
			addConductance(sys, el.A, el.B, 1/el.Value)
		case netlist.CurrentSource:
			addCurrentSource(sys, el.A, el.B, el.Value)
		case netlist.VoltageSource:
			sys.VRefs = append(sys.VRefs, VRef{Name: el.Name, Row: branch, A: rowOf(el.A), B: rowOf(el.B)})
			addVoltageBranch(sys, el.A, el.B, el.Value, branch)
			branch++
		case netlist.Inductor:
			sys.VRefs = append(sys.VRefs, VRef{Name: el.Name, Row: branch, A: rowOf(el.A), B: rowOf(el.B)})
			addVoltageBranch(sys, el.A, el.B, 0, branch)
			branch++
		case netlist.Capacitor:
		case netlist.Diode:
			sys.Diodes = append(sys.Diodes, Diode{
				Name: el.Name, ANode: rowOf(el.A), BNode: rowOf(el.B),
				Model: diodeModel(el),
			})
		}
	}
	return sys, nil
}

func rowOf(node int) int {
	if node == 0 {
		return -1
	}
	return node - 1
}

func addConductance(sys *System, a, b int, g float64) {
	ra, rb := rowOf(a), rowOf(b)
	if ra >= 0 {
		sys.A.Add(ra, ra, g)
	}
	if rb >= 0 {
		sys.A.Add(rb, rb, g)
	}
	if ra >= 0 && rb >= 0 {
		sys.A.Add(ra, rb, -g)
		sys.A.Add(rb, ra, -g)
	}
}

func addCurrentSource(sys *System, a, b int, i float64) {
	ra, rb := rowOf(a), rowOf(b)
	if ra >= 0 {
		sys.B[ra] -= i
	}
	if rb >= 0 {
		sys.B[rb] += i
	}
}

func addVoltageBranch(sys *System, a, b int, v float64, row int) {
	ra, rb := rowOf(a), rowOf(b)
	sys.B[row] = v
	if ra >= 0 {
		sys.A.Add(row, ra, 1)
		sys.A.Add(ra, row, 1)
	}
	if rb >= 0 {
		sys.A.Add(row, rb, -1)
		sys.A.Add(rb, row, -1)
	}
}

func diodeModel(el netlist.IndexedElement) DiodeModel {
	model := DefaultDiode()
	if el.IS != 0 {
		model.IS = el.IS
	}
	if el.VT != 0 {
		model.VT = el.VT
	}
	return model
}
