package netlist

import (
	"bufio"
	"bytes"
	"fmt"
	"strconv"
	"strings"
)

func ParseText(data []byte) (*Netlist, error) {
	nl := &Netlist{Ground: "0"}
	sc := bufio.NewScanner(bytes.NewReader(data))
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		el, err := parseTextLine(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNo, err)
		}
		nl.Elements = append(nl.Elements, el)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(nl.Elements) == 0 {
		return nil, &Error{Code: ErrEmpty, Message: "netlist contains no elements"}
	}
	return nl, nil
}

func parseTextLine(line string) (Element, error) {
	fields := strings.Fields(line)
	if len(fields) < 4 {
		return Element{}, &Error{Code: ErrBadSyntax, Message: "expected: name kind a b [value] or name a b value"}
	}
	el := Element{Name: fields[0]}
	var kind Kind
	var valuePos int
	if k, ok := FromString(fields[1]); ok {
		kind = k
		el.A = fields[2]
		el.B = fields[3]
		valuePos = 4
	} else {
		k, ok := KindFromName(fields[0])
		if !ok {
			return Element{}, &Error{Code: ErrUnknownKind, Message: "unknown element kind " + fields[1]}
		}
		kind = k
		el.A = fields[1]
		el.B = fields[2]
		valuePos = 3
	}
	el.Kind = kind
	if len(fields) > valuePos && !strings.Contains(fields[valuePos], "=") {
		v, err := strconv.ParseFloat(fields[valuePos], 64)
		if err != nil {
			return Element{}, &Error{Code: ErrBadSyntax, Message: "invalid value " + fields[valuePos]}
		}
		el.Value = v
		valuePos++
	}
	for _, kv := range fields[valuePos:] {
		pair := strings.SplitN(kv, "=", 2)
		if len(pair) != 2 {
			return Element{}, &Error{Code: ErrBadSyntax, Message: "invalid parameter " + kv}
		}
		v, err := strconv.ParseFloat(pair[1], 64)
		if err != nil {
			return Element{}, &Error{Code: ErrBadSyntax, Message: "invalid parameter " + kv}
		}
		switch pair[0] {
		case "ic":
			el.IC = v
		case "il0":
			el.IL0 = v
		case "is":
			el.IS = v
		case "vt":
			el.VT = v
		default:
			return Element{}, &Error{Code: ErrBadSyntax, Message: "unknown parameter " + pair[0]}
		}
	}
	return el, nil
}

func KindFromName(name string) (Kind, bool) {
	if name == "" {
		return 0, false
	}
	switch name[0] {
	case 'R', 'r':
		return Resistor, true
	case 'C', 'c':
		return Capacitor, true
	case 'L', 'l':
		return Inductor, true
	case 'V', 'v':
		return VoltageSource, true
	case 'I', 'i':
		return CurrentSource, true
	case 'D', 'd':
		return Diode, true
	}
	return 0, false
}
