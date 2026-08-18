package netlist

import (
	"fmt"
)

func Validate(nl *Netlist) error {
	if len(nl.Elements) == 0 {
		return &Error{Code: ErrEmpty, Message: "netlist contains no elements"}
	}
	seen := make(map[string]bool)
	hasGround := false
	for i := range nl.Elements {
		el := &nl.Elements[i]
		if el.Name == "" {
			return &Error{Code: ErrBadSyntax, Message: "element missing name"}
		}
		if seen[el.Name] {
			return &Error{Code: ErrDuplicateName, Message: "duplicate element name " + el.Name}
		}
		seen[el.Name] = true
		if el.A == "" || el.B == "" {
			return &Error{Code: ErrBadNode, Message: "element " + el.Name + " has empty node"}
		}
		if el.A == el.B {
			return &Error{Code: ErrBadNode, Message: "element " + el.Name + " connects the same node twice"}
		}
		if isGroundNode(el.A) || isGroundNode(el.B) {
			hasGround = true
		}
		switch el.Kind {
		case Resistor:
			if el.Value == 0 {
				return &Error{Code: ErrZeroValue, Message: "resistor " + el.Name + " has zero resistance"}
			}
		case Capacitor:
			if el.Value == 0 {
				return &Error{Code: ErrZeroValue, Message: "capacitor " + el.Name + " has zero capacitance"}
			}
		case Inductor:
			if el.Value == 0 {
				return &Error{Code: ErrZeroValue, Message: "inductor " + el.Name + " has zero inductance"}
			}
		case VoltageSource, CurrentSource, Diode:
		default:
			return &Error{Code: ErrUnknownKind, Message: "element " + el.Name + " has unknown kind"}
		}
	}
	if !hasGround {
		return &Error{Code: ErrMissingGround, Message: "netlist has no ground reference node (use 0 or gnd)"}
	}
	return nil
}

func NodeNames(nl *Netlist) []string {
	set := make(map[string]bool)
	for _, el := range nl.Elements {
		if !isGroundNode(el.A) {
			set[el.A] = true
		}
		if !isGroundNode(el.B) {
			set[el.B] = true
		}
	}
	names := make([]string, 0, len(set))
	for name := range set {
		names = append(names, name)
	}
	return names
}

func DescribeProblem(code string) string {
	switch code {
	case ErrUnknownKind:
		return "one or more elements use a kind that is not R, C, L, V, I or D"
	case ErrMissingGround:
		return "every netlist needs a ground reference node named 0 or gnd"
	case ErrZeroValue:
		return "passive element values must be non-zero"
	case ErrDuplicateName:
		return "element names must be unique"
	case ErrVoltageLoop:
		return "voltage sources (and DC-shorted inductors) form a loop with no resistance"
	case ErrFloatingNode:
		return fmt.Sprintf("a node is not connected to the ground reference")
	case ErrBadNode:
		return "element node references are invalid"
	}
	return "netlist is invalid"
}
