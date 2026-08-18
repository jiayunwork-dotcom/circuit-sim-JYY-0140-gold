package transient

import (
	"circuit-sim/internal/mna"
	"circuit-sim/internal/netlist"
)

func Run(nl *netlist.Netlist, dt, tstop float64) (*Result, error) {
	if err := CheckLimits(dt, tstop); err != nil {
		return nil, err
	}
	idx, err := netlist.Prepare(nl)
	if err != nil {
		return nil, err
	}
	nodes := nonGroundNames(idx)
	st := InitialState(idx)
	res := NewResult(nodes, int(tstop/dt)+1)
	cur := dt
	min := minStep(dt)
	x0 := make([]float64, mnaUnknowns(idx))
	t := 0.0
	for {
		sys, err := mna.BuildTranSystem(idx, cur, st)
		if err != nil {
			return nil, err
		}
		x, _, err := mna.NewtonSolve(sys, x0)
		if err != nil {
			if !isRetryable(err) || !canBackoff(cur, min) {
				return nil, err
			}
			cur /= 2
			continue
		}
		res.Add(t, x, idx)
		updateState(idx, st, x, sys)
		x0 = x
		t += cur
		if t > tstop {
			return res, nil
		}
	}
}

func mnaUnknowns(idx *netlist.Indexed) int {
	nv := idx.NonGroundNodes()
	nsrc := idx.Count(netlist.VoltageSource) + idx.Count(netlist.Inductor)
	return nv + nsrc
}
