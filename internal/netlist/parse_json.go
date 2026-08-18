package netlist

import (
	"encoding/json"
	"fmt"
)

type rawElement struct {
	Name  string   `json:"name"`
	Kind  string   `json:"kind"`
	A     string   `json:"a"`
	B     string   `json:"b"`
	Value *float64 `json:"value"`
	IC    *float64 `json:"ic"`
	IL0   *float64 `json:"il0"`
	IS    *float64 `json:"is"`
	VT    *float64 `json:"vt"`
}

type rawNetlist struct {
	Ground   string        `json:"ground"`
	Elements []rawElement  `json:"elements"`
}

func ParseJSON(data []byte) (*Netlist, error) {
	var raw rawNetlist
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, &Error{Code: ErrBadSyntax, Message: "invalid json: " + err.Error()}
	}
	nl := &Netlist{Ground: normalizeGround(raw.Ground)}
	if nl.Ground == "" {
		nl.Ground = "0"
	}
	for _, re := range raw.Elements {
		el, err := rawToElement(re)
		if err != nil {
			return nil, err
		}
		nl.Elements = append(nl.Elements, el)
	}
	if len(nl.Elements) == 0 {
		return nil, &Error{Code: ErrEmpty, Message: "netlist contains no elements"}
	}
	return nl, nil
}

func rawToElement(re rawElement) (Element, error) {
	if re.Name == "" {
		return Element{}, &Error{Code: ErrBadSyntax, Message: "element missing name"}
	}
	kind, ok := FromString(re.Kind)
	if !ok {
		return Element{}, &Error{Code: ErrUnknownKind, Message: "unknown element kind " + re.Kind}
	}
	el := Element{Name: re.Name, Kind: kind, A: re.A, B: re.B}
	if re.Value != nil {
		el.Value = *re.Value
	}
	if re.IC != nil {
		el.IC = *re.IC
	}
	if re.IL0 != nil {
		el.IL0 = *re.IL0
	}
	if re.IS != nil {
		el.IS = *re.IS
	}
	if re.VT != nil {
		el.VT = *re.VT
	}
	return el, nil
}

func MarshalJSON(nl *Netlist) ([]byte, error) {
	type outElement struct {
		Name  string  `json:"name"`
		Kind  string  `json:"kind"`
		A     string  `json:"a"`
		B     string  `json:"b"`
		Value float64 `json:"value"`
		IC    float64 `json:"ic,omitempty"`
		IL0   float64 `json:"il0,omitempty"`
		IS    float64 `json:"is,omitempty"`
		VT    float64 `json:"vt,omitempty"`
	}
	out := struct {
		Ground   string       `json:"ground"`
		Elements []outElement `json:"elements"`
	}{Ground: nl.Ground}
	for _, el := range nl.Elements {
		oe := outElement{Name: el.Name, Kind: el.Kind.String(), A: el.A, B: el.B, Value: el.Value,
			IC: el.IC, IL0: el.IL0, IS: el.IS, VT: el.VT}
		out.Elements = append(out.Elements, oe)
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal netlist: %w", err)
	}
	return data, nil
}
