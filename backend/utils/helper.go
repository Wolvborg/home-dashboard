package utils

import "math"

func Round2(n float64) float64 {
	return math.Round(n*100) / 100
}
