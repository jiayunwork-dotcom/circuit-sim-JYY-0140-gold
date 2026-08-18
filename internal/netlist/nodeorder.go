package netlist

type NodeMap struct {
	ByName map[string]int
	Names  []string
	Ground int
}

func BuildNodeMap(nl *Netlist) *NodeMap {
	nm := &NodeMap{ByName: make(map[string]int)}
	nm.add("0")
	nm.Ground = 0
	for _, el := range nl.Elements {
		nm.add(el.A)
		nm.add(el.B)
	}
	return nm
}

func (nm *NodeMap) add(name string) int {
	if isGroundNode(name) {
		name = "0"
	}
	if idx, ok := nm.ByName[name]; ok {
		return idx
	}
	idx := len(nm.Names)
	nm.ByName[name] = idx
	nm.Names = append(nm.Names, name)
	return idx
}

func (nm *NodeMap) ID(name string) int {
	if isGroundNode(name) {
		name = "0"
	}
	return nm.ByName[name]
}

func (nm *NodeMap) Name(id int) string {
	return nm.Names[id]
}

func (nm *NodeMap) NonGround() int {
	return len(nm.Names) - 1
}

func (nm *NodeMap) GroundID() int {
	return nm.Ground
}

func (nm *NodeMap) IsGround(id int) bool {
	return id == nm.Ground
}
