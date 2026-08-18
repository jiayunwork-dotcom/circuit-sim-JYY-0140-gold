package transient

import (
	"circuit-sim/internal/mna"
	"circuit-sim/internal/netlist"
)

func InitialState(idx *netlist.Indexed) *mna.State {
	st := &mna.State{}
	for _, el := range idx.Elements {
		switch el.Kind {
		case netlist.Capacitor:
			st.CV = append(st.CV, el.IC)
		case netlist.Inductor:
			st.IL = append(st.IL, el.IL0)
		}
	}
	return st
}

func voltageOf(x []float64, node int) float64 {
	if node == 0 {
		return 0
	}
	return x[node-1]
}

func updateState(idx *netlist.Indexed, st *mna.State, x []float64, sys *mna.System) {
	capIdx := 0
	indIdx := 0
	for _, el := range idx.Elements {
		switch el.Kind {
		case netlist.Capacitor:
			st.CV[capIdx] = voltageOf(x, el.A) - voltageOf(x, el.B)
			capIdx++
		case netlist.Inductor:
			st.IL[indIdx] = branchCurrentOf(sys, x, el.Name)
			indIdx++
		}
	}
}

func branchCurrentOf(sys *mna.System, x []float64, name string) float64 {
	for _, vref := range sys.VRefs {
		if vref.Name == name {
			return x[vref.Row]
		}
	}
	return 0
}
