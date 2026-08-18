package netlist

type IndexedElement struct {
	Name  string
	Kind  Kind
	A     int
	B     int
	Value float64
	IC    float64
	IL0   float64
	IS    float64
	VT    float64
}

type Indexed struct {
	Elements []IndexedElement
	NM       *NodeMap
}

func (nm *NodeMap) Index(nl *Netlist) *Indexed {
	idx := &Indexed{NM: nm}
	for _, el := range nl.Elements {
		idx.Elements = append(idx.Elements, IndexedElement{
			Name:  el.Name,
			Kind:  el.Kind,
			A:     nm.ID(el.A),
			B:     nm.ID(el.B),
			Value: el.Value,
			IC:    el.IC,
			IL0:   el.IL0,
			IS:    el.IS,
			VT:    el.VT,
		})
	}
	return idx
}

func (idx *Indexed) Count(kind Kind) int {
	n := 0
	for _, el := range idx.Elements {
		if el.Kind == kind {
			n++
		}
	}
	return n
}

func (idx *Indexed) NonGroundNodes() int {
	return idx.NM.NonGround()
}

func (idx *Indexed) NodeName(id int) string {
	return idx.NM.Name(id)
}

func (idx *Indexed) IsGround(id int) bool {
	return idx.NM.IsGround(id)
}
