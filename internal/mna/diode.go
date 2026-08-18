package mna

import "math"

type DiodeModel struct {
	IS float64
	VT float64
}

func DefaultDiode() DiodeModel {
	return DiodeModel{IS: 1e-12, VT: 0.02585}
}

func (d DiodeModel) Current(v float64) float64 {
	vn := v / d.VT
	if vn > 60 {
		vn = 60
	}
	if vn < -80 {
		return -d.IS
	}
	return d.IS * (math.Exp(vn) - 1)
}

func (d DiodeModel) Conductance(v float64) float64 {
	vn := v / d.VT
	if vn > 60 {
		vn = 60
	}
	if vn < -80 {
		return 0
	}
	return d.IS / d.VT * math.Exp(vn)
}
