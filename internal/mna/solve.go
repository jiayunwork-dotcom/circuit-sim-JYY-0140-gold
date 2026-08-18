package mna

import "circuit-sim/internal/netlist"

type DCSolution struct {
	NodeVoltages   map[string]float64
	SourceCurrents map[string]float64
	Iterations     int
}

func (s *DCSolution) NodeVoltage(name string) (float64, bool) {
	v, ok := s.NodeVoltages[name]
	return v, ok
}

func (s *DCSolution) SourceCurrent(name string) (float64, bool) {
	v, ok := s.SourceCurrents[name]
	return v, ok
}

func SolveDC(nl *netlist.Netlist) (*DCSolution, error) {
	idx, err := netlist.Prepare(nl)
	if err != nil {
		return nil, err
	}
	sys, err := BuildLinear(idx)
	if err != nil {
		return nil, err
	}
	x0 := make([]float64, sys.N)
	x, iter, err := NewtonSolve(sys, x0)
	if err != nil {
		return nil, err
	}
	if err := CheckSolution(sys, x); err != nil {
		return nil, err
	}
	sol := &DCSolution{
		NodeVoltages:   make(map[string]float64),
		SourceCurrents: make(map[string]float64),
		Iterations:     iter,
	}
	for nodeID := 1; nodeID < len(idx.NM.Names); nodeID++ {
		sol.NodeVoltages[idx.NM.Name(nodeID)] = x[nodeID-1]
	}
	for _, vref := range sys.VRefs {
		sol.SourceCurrents[vref.Name] = x[vref.Row]
	}
	return sol, nil
}
