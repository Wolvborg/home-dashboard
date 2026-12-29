package stats

import "math"

func round2(n float64) float64 {
	return math.Round(n*100) / 100
}
