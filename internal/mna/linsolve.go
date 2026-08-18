package mna

type SingularError struct {
	Message string
}

func (e *SingularError) Error() string { return e.Message }

func NewSingularError(msg string) *SingularError {
	return &SingularError{Message: msg}
}

const SingularTol = 1e-12

func FactorLU(m *Matrix) (*Matrix, []int, error) {
	n := m.N
	lu := m.Copy()
	piv := make([]int, n)
	for i := range piv {
		piv[i] = i
	}
	scale := lu.MaxAbs()
	if scale == 0 {
		return nil, nil, NewSingularError("matrix is all zero")
	}
	threshold := scale * SingularTol
	for col := 0; col < n; col++ {
		best := col
		bestVal := abs(lu.At(col, col))
		for row := col + 1; row < n; row++ {
			v := abs(lu.At(row, col))
			if v > bestVal {
				bestVal = v
				best = row
			}
		}
		if bestVal <= threshold {
			return nil, nil, NewSingularError("near-zero pivot at column " + itoa(col))
		}
		if best != col {
			for j := 0; j < n; j++ {
				a := lu.At(col, j)
				b := lu.At(best, j)
				lu.Set(col, j, b)
				lu.Set(best, j, a)
			}
			piv[col], piv[best] = piv[best], piv[col]
		}
		pivot := lu.At(col, col)
		for row := col + 1; row < n; row++ {
			factor := lu.At(row, col) / pivot
			lu.Set(row, col, factor)
			for j := col + 1; j < n; j++ {
				lu.Add(row, j, -factor*lu.At(col, j))
			}
		}
	}
	return lu, piv, nil
}

func SolveLU(lu *Matrix, piv []int, b []float64) ([]float64, error) {
	n := lu.N
	y := make([]float64, n)
	for i := 0; i < n; i++ {
		sum := b[piv[i]]
		for j := 0; j < i; j++ {
			sum -= lu.At(i, j) * y[j]
		}
		y[i] = sum
	}
	x := make([]float64, n)
	for i := n - 1; i >= 0; i-- {
		sum := y[i]
		for j := i + 1; j < n; j++ {
			sum -= lu.At(i, j) * x[j]
		}
		diag := lu.At(i, i)
		if diag == 0 {
			return nil, NewSingularError("zero diagonal during back substitution")
		}
		x[i] = sum / diag
	}
	return x, nil
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
