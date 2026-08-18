package transient

type LimitError struct {
	Message string
}

func (e *LimitError) Error() string { return e.Message }

const MaxSteps = 20000

func CheckLimits(dt, tstop float64) error {
	if dt <= 0 {
		return &LimitError{Message: "dt must be positive"}
	}
	if tstop < dt {
		return &LimitError{Message: "tstop must be at least dt"}
	}
	steps := int(tstop/dt) + 1
	if steps > MaxSteps {
		return &LimitError{Message: "step count " + itoa(steps) + " exceeds limit " + itoa(MaxSteps)}
	}
	return nil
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
