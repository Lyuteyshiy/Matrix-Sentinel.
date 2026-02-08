package util

import "math"

func FindMinExecutionTime(matrix [][]float64) float64 {
	min := math.MaxFloat64
	for _, row := range matrix {
		for _, t := range row {
			if t < min && t > 0 {
				min = t // bottleneck
			}
		}
	}
	return min
}
