package netlist

func CheckVoltageLoops(idx *Indexed) error {
	n := len(idx.NM.Names)
	parent := make([]int, n)
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(x int) int {
		if parent[x] != x {
			parent[x] = find(parent[x])
		}
		return parent[x]
	}
	union := func(x, y int) bool {
		rx, ry := find(x), find(y)
		if rx == ry {
			return false
		}
		parent[ry] = rx
		return true
	}
	for _, el := range idx.Elements {
		if el.Kind == VoltageSource || el.Kind == Inductor {
			if !union(el.A, el.B) {
				return &Error{Code: ErrVoltageLoop, Message: "voltage source / inductor loop without resistance involving " + el.Name}
			}
		}
	}
	return nil
}
