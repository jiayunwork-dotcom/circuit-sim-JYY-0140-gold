package transient

import "circuit-sim/internal/netlist"

type Result struct {
	T      []float64
	Nodes  []string
	Values [][]float64
}

func NewResult(nodes []string, capacity int) *Result {
	r := &Result{Nodes: nodes, T: make([]float64, 0, capacity)}
	r.Values = make([][]float64, len(nodes))
	for i := range r.Values {
		r.Values[i] = make([]float64, 0, capacity)
	}
	return r
}

func (r *Result) Add(t float64, x []float64, idx *netlist.Indexed) {
	r.T = append(r.T, t)
	for i, name := range r.Nodes {
		id := idx.NM.ID(name)
		r.Values[i] = append(r.Values[i], voltageOf(x, id))
	}
}

func (r *Result) Series(node string) ([]float64, bool) {
	for i, n := range r.Nodes {
		if n == node {
			return r.Values[i], true
		}
	}
	return nil, false
}

func nonGroundNames(idx *netlist.Indexed) []string {
	names := make([]string, 0, len(idx.NM.Names)-1)
	for id := 1; id < len(idx.NM.Names); id++ {
		names = append(names, idx.NM.Name(id))
	}
	return names
}
