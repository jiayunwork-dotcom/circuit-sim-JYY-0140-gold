package mna

type Companion struct {
	G float64
	I float64
}

func CapacitorCompanion(c, dt, vPrev float64) Companion {
	g := c / dt
	return Companion{G: g, I: g * vPrev}
}

func InductorCompanion(l, dt, iPrev float64) Companion {
	return Companion{G: dt / l, I: iPrev}
}
