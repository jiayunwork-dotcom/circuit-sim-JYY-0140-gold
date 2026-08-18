package mna

import "circuit-sim/internal/netlist"

type State struct {
	CV []float64
	IL []float64
}

func BuildTranSystem(idx *netlist.Indexed, dt float64, st *State) (*System, error) {
	nv := idx.NonGroundNodes()
	nsrc := idx.Count(netlist.VoltageSource) + idx.Count(netlist.Inductor)
	total := nv + nsrc
	sys := &System{
		A:     NewMatrix(total),
		B:     make([]float64, total),
		N:     total,
		NV:    nv,
		VRefs: make([]VRef, 0, nsrc),
	}
	capIdx := 0
	indIdx := 0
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
			comp := InductorCompanion(el.Value, dt, st.IL[indIdx])
			indIdx++
			sys.VRefs = append(sys.VRefs, VRef{Name: el.Name, Row: branch, A: rowOf(el.A), B: rowOf(el.B)})
			addInductorBranch(sys, el.A, el.B, comp, branch)
			branch++
		case netlist.Capacitor:
			comp := CapacitorCompanion(el.Value, dt, st.CV[capIdx])
			capIdx++
			addConductance(sys, el.A, el.B, comp.G)
			addInjectedCurrent(sys, el.A, el.B, comp.I)
		case netlist.Diode:
			sys.Diodes = append(sys.Diodes, Diode{
				Name: el.Name, ANode: rowOf(el.A), BNode: rowOf(el.B),
				Model: diodeModel(el),
			})
		}
	}
	return sys, nil
}

func addInductorBranch(sys *System, a, b int, comp Companion, row int) {
	ra, rb := rowOf(a), rowOf(b)
	sys.B[row] = comp.I
	sys.A.Set(row, row, 1)
	if ra >= 0 {
		sys.A.Add(row, ra, -comp.G)
		sys.A.Add(ra, row, 1)
	}
	if rb >= 0 {
		sys.A.Add(row, rb, comp.G)
		sys.A.Add(rb, row, -1)
	}
}

func addInjectedCurrent(sys *System, a, b int, i float64) {
	ra, rb := rowOf(a), rowOf(b)
	if ra >= 0 {
		sys.B[ra] += i
	}
	if rb >= 0 {
		sys.B[rb] -= i
	}
}
