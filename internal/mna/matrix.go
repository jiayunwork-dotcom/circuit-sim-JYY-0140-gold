package mna

type Matrix struct {
	N    int
	Data []float64
}

func NewMatrix(n int) *Matrix {
	return &Matrix{N: n, Data: make([]float64, n*n)}
}

func (m *Matrix) At(i, j int) float64 {
	return m.Data[i*m.N+j]
}

func (m *Matrix) Set(i, j int, v float64) {
	m.Data[i*m.N+j] = v
}

func (m *Matrix) Add(i, j int, v float64) {
	m.Data[i*m.N+j] += v
}

func (m *Matrix) Copy() *Matrix {
	out := &Matrix{N: m.N, Data: make([]float64, len(m.Data))}
	copy(out.Data, m.Data)
	return out
}

func (m *Matrix) CopyFrom(src *Matrix) {
	m.N = src.N
	copy(m.Data, src.Data)
}

func (m *Matrix) Row(i int) []float64 {
	return m.Data[i*m.N : (i+1)*m.N]
}

func (m *Matrix) MaxAbs() float64 {
	max := 0.0
	for _, v := range m.Data {
		av := v
		if av < 0 {
			av = -av
		}
		if av > max {
			max = av
		}
	}
	return max
}
