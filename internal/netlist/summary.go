package netlist

import "fmt"

type Summary struct {
	ElementCount map[Kind]int
	Nodes        []string
	Ground       string
}

func Summarize(nl *Netlist) *Summary {
	s := &Summary{ElementCount: make(map[Kind]int)}
	seen := make(map[string]bool)
	for _, el := range nl.Elements {
		s.ElementCount[el.Kind]++
		if !isGroundNode(el.A) {
			seen[el.A] = true
		}
		if !isGroundNode(el.B) {
			seen[el.B] = true
		}
	}
	for name := range seen {
		s.Nodes = append(s.Nodes, name)
	}
	s.Ground = nl.Ground
	return s
}

func (s *Summary) String() string {
	out := "netlist: "
	kinds := []Kind{Resistor, Capacitor, Inductor, VoltageSource, CurrentSource, Diode}
	first := true
	for _, k := range kinds {
		if s.ElementCount[k] == 0 {
			continue
		}
		if !first {
			out += ", "
		}
		first = false
		out += fmt.Sprintf("%d %s", s.ElementCount[k], ParseNamed(k))
	}
	out += fmt.Sprintf("; %d nodes (ground %s)", len(s.Nodes), s.Ground)
	return out
}
