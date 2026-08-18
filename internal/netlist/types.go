package netlist

import (
	"errors"
)

type Kind int

const (
	Resistor Kind = iota
	Capacitor
	Inductor
	VoltageSource
	CurrentSource
	Diode
)

func (k Kind) String() string {
	switch k {
	case Resistor:
		return "R"
	case Capacitor:
		return "C"
	case Inductor:
		return "L"
	case VoltageSource:
		return "V"
	case CurrentSource:
		return "I"
	case Diode:
		return "D"
	}
	return "?"
}

func FromString(s string) (Kind, bool) {
	switch s {
	case "R", "r", "resistor", "RES":
		return Resistor, true
	case "C", "c", "capacitor", "CAP":
		return Capacitor, true
	case "L", "l", "inductor", "IND":
		return Inductor, true
	case "V", "v", "voltage", "VSRC":
		return VoltageSource, true
	case "I", "i", "current", "ISRC":
		return CurrentSource, true
	case "D", "d", "diode", "DIO":
		return Diode, true
	}
	return 0, false
}

type Element struct {
	Name  string
	Kind  Kind
	A     string
	B     string
	Value float64
	IC    float64
	IL0   float64
	IS    float64
	VT    float64
}

type Netlist struct {
	Elements []Element
	Ground   string
}

type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Message }

const (
	ErrEmpty         = "empty_netlist"
	ErrUnknownKind   = "unknown_element_kind"
	ErrMissingGround = "missing_ground"
	ErrZeroValue     = "zero_value"
	ErrDuplicateName = "duplicate_name"
	ErrBadNode       = "bad_node"
	ErrVoltageLoop   = "voltage_loop"
	ErrFloatingNode  = "floating_node"
	ErrBadSyntax     = "bad_syntax"
)

func IsError(err error, code string) bool {
	var e *Error
	if errors.As(err, &e) {
		return e.Code == code
	}
	return false
}
