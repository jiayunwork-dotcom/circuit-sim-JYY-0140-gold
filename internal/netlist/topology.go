package netlist

func CheckConnected(idx *Indexed) error {
	n := len(idx.NM.Names)
	adj := make([][]int, n)
	for _, el := range idx.Elements {
		adj[el.A] = append(adj[el.A], el.B)
		adj[el.B] = append(adj[el.B], el.A)
	}
	seen := make([]bool, n)
	queue := []int{idx.NM.GroundID()}
	seen[idx.NM.GroundID()] = true
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, nb := range adj[cur] {
			if !seen[nb] {
				seen[nb] = true
				queue = append(queue, nb)
			}
		}
	}
	for id, ok := range seen {
		if !ok {
			return &Error{Code: ErrFloatingNode, Message: "node " + idx.NM.Name(id) + " is not connected to ground"}
		}
	}
	return nil
}
