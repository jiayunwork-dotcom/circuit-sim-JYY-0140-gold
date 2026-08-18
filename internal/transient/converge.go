package transient

import "circuit-sim/internal/mna"

const maxBackoff = 8

func isRetryable(err error) bool {
	_, isNewton := err.(*mna.NewtonError)
	_, isSingular := err.(*mna.SingularError)
	return isNewton || isSingular
}

func canBackoff(cur, min float64) bool {
	return cur > min
}

func minStep(dt float64) float64 {
	for i := 0; i < maxBackoff; i++ {
		dt /= 2
	}
	return dt
}
