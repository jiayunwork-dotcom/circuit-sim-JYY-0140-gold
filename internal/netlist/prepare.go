package netlist

func Prepare(nl *Netlist) (*Indexed, error) {
	if err := Validate(nl); err != nil {
		return nil, err
	}
	nm := BuildNodeMap(nl)
	idx := nm.Index(nl)
	if err := CheckConnected(idx); err != nil {
		return nil, err
	}
	if err := CheckVoltageLoops(idx); err != nil {
		return nil, err
	}
	return idx, nil
}
