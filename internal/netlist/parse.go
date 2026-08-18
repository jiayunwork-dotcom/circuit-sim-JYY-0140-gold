package netlist

import (
	"strings"
)

func Parse(data []byte) (*Netlist, error) {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" {
		return nil, &Error{Code: ErrEmpty, Message: "empty netlist"}
	}
	if strings.HasPrefix(trimmed, "{") {
		return ParseJSON(data)
	}
	return ParseText(data)
}

func ParseNamed(kind Kind) string {
	switch kind {
	case Resistor:
		return "resistor"
	case Capacitor:
		return "capacitor"
	case Inductor:
		return "inductor"
	case VoltageSource:
		return "voltage source"
	case CurrentSource:
		return "current source"
	case Diode:
		return "diode"
	}
	return "element"
}

func normalizeGround(g string) string {
	if g == "gnd" || g == "GND" {
		return "0"
	}
	return g
}

func isGroundNode(n string) bool {
	return n == "0" || n == "gnd" || n == "GND"
}
