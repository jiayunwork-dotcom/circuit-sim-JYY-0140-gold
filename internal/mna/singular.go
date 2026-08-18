package mna

import "circuit-sim/internal/netlist"

func DiagnoseSingular(idx *netlist.Indexed) string {
	low := make([]string, 0, 2)
	for id := 1; id < len(idx.NM.Names); id++ {
		deg := 0
		for _, el := range idx.Elements {
			if el.A == id || el.B == id {
				deg++
			}
		}
		if deg <= 1 {
			low = append(low, idx.NM.Name(id))
		}
	}
	if len(low) > 0 {
		return "nodes with at most one connection: " + joinNames(low)
	}
	return "voltage-source loop, conflicting sources, or a node driven only by current sources"
}

func joinNames(names []string) string {
	out := ""
	for i, n := range names {
		if i > 0 {
			out += ", "
		}
		out += n
	}
	return out
}
