package mna

const (
	NewtonMaxIter    = 60
	NewtonTol        = 1e-10
	diodeVoltageStep = 0.2
)

type NewtonError struct {
	Message string
	Iter    int
}

func (e *NewtonError) Error() string { return e.Message }

func NewtonSolve(sys *System, x0 []float64) ([]float64, int, error) {
	x := make([]float64, sys.N)
	copy(x, x0)
	jac := NewMatrix(sys.N)
	rhs := make([]float64, sys.N)
	mv := make([]float64, sys.N)
	for iter := 1; iter <= NewtonMaxIter; iter++ {
		jac.CopyFrom(sys.A)
		for i := range rhs {
			rhs[i] = 0
		}
		for _, d := range sys.Diodes {
			va := sys.NodeVoltage(x, d.ANode)
			vb := sys.NodeVoltage(x, d.BNode)
			vd := va - vb
			g := d.Model.Conductance(vd)
			id := d.Model.Current(vd)
			if d.ANode >= 0 {
				jac.Add(d.ANode, d.ANode, g)
				if d.BNode >= 0 {
					jac.Add(d.ANode, d.BNode, -g)
				}
				rhs[d.ANode] += g*vd - id
			}
			if d.BNode >= 0 {
				jac.Add(d.BNode, d.BNode, g)
				if d.ANode >= 0 {
					jac.Add(d.BNode, d.ANode, -g)
				}
				rhs[d.BNode] += -g*vd + id
			}
		}
		matVec(jac, x, mv)
		for i := range rhs {
			rhs[i] += sys.B[i] - mv[i]
		}
		lu, piv, err := FactorLU(jac)
		if err != nil {
			return nil, iter, err
		}
		dx, err := SolveLU(lu, piv, rhs)
		if err != nil {
			return nil, iter, err
		}
		norm := maxAbsVec(dx)
		limitDiodeStep(sys, dx)
		for i := range x {
			x[i] += dx[i]
		}
		if norm < NewtonTol {
			return x, iter, nil
		}
	}
	return x, NewtonMaxIter, &NewtonError{Message: "newton iteration failed to converge", Iter: NewtonMaxIter}
}

func limitDiodeStep(sys *System, dx []float64) {
	for _, d := range sys.Diodes {
		var da, db float64
		if d.ANode >= 0 {
			da = dx[d.ANode]
		}
		if d.BNode >= 0 {
			db = dx[d.BNode]
		}
		dv := da - db
		av := dv
		if av < 0 {
			av = -av
		}
		if av <= diodeVoltageStep {
			continue
		}
		factor := diodeVoltageStep / av
		if d.ANode >= 0 {
			dx[d.ANode] *= factor
		}
		if d.BNode >= 0 {
			dx[d.BNode] *= factor
		}
	}
}

func matVec(m *Matrix, v, out []float64) {
	n := m.N
	for i := 0; i < n; i++ {
		sum := 0.0
		row := m.Row(i)
		for j := 0; j < n; j++ {
			sum += row[j] * v[j]
		}
		out[i] = sum
	}
}

func maxAbsVec(v []float64) float64 {
	max := 0.0
	for _, x := range v {
		if a := abs(x); a > max {
			max = a
		}
	}
	return max
}
