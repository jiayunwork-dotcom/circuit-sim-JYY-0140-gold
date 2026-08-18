package transient

import "math"

func EstimateTimeConstant(res *Result, node string) (float64, bool) {
	vals, ok := res.Series(node)
	if !ok || len(vals) < 3 || len(vals) != len(res.T) {
		return 0, false
	}
	v0 := vals[0]
	vEnd := vals[len(vals)-1]
	span := vEnd - v0
	if span == 0 {
		return 0, false
	}
	target := v0 + span*0.632
	for i := 1; i < len(vals); i++ {
		if vals[i] >= target {
			t0 := res.T[i-1]
			t1 := res.T[i]
			y0 := vals[i-1]
			y1 := vals[i]
			if y1 == y0 {
				return t1, true
			}
			fraction := (target - y0) / (y1 - y0)
			tau := t0 + fraction*(t1-t0)
			if math.IsNaN(tau) || math.IsInf(tau, 0) {
				return 0, false
			}
			return tau, true
		}
	}
	return 0, false
}

type NodeReport struct {
	Node    string
	Start   float64
	End     float64
	Settled bool
}

func Report(res *Result, settleTol float64) []NodeReport {
	out := make([]NodeReport, 0, len(res.Nodes))
	for i, node := range res.Nodes {
		vals := res.Values[i]
		start := vals[0]
		end := vals[len(vals)-1]
		settled := true
		if len(vals) >= 2 {
			last := vals[len(vals)-1]
			prev := vals[len(vals)-2]
			if math.Abs(last-prev) > settleTol {
				settled = false
			}
		}
		out = append(out, NodeReport{Node: node, Start: start, End: end, Settled: settled})
	}
	return out
}
