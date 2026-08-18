package mna

import (
	"math"
	"strconv"
)

func SolutionResidual(sys *System, x []float64) float64 {
	n := sys.N
	r := make([]float64, n)
	for i := 0; i < n; i++ {
		row := sys.A.Row(i)
		sum := -sys.B[i]
		for j := 0; j < n; j++ {
			sum += row[j] * x[j]
		}
		r[i] = sum
	}
	for _, d := range sys.Diodes {
		va := sys.NodeVoltage(x, d.ANode)
		vb := sys.NodeVoltage(x, d.BNode)
		id := d.Model.Current(va - vb)
		if d.ANode >= 0 {
			r[d.ANode] += id
		}
		if d.BNode >= 0 {
			r[d.BNode] -= id
		}
	}
	return maxAbsVec(r)
}

type ResidualError struct {
	Message string
	Value   float64
}

func (e *ResidualError) Error() string { return e.Message }

const ResidualTol = 1e-8

func CheckSolution(sys *System, x []float64) error {
	for _, v := range x {
		if math.IsNaN(v) {
			return &ResidualError{Message: "solution contains NaN", Value: math.NaN()}
		}
	}
	val := SolutionResidual(sys, x)
	if val > ResidualTol {
		return &ResidualError{Message: "solution residual too large: " + formatFloat(val), Value: val}
	}
	return nil
}

func formatFloat(v float64) string {
	return strconv.FormatFloat(v, 'g', 6, 64)
}
