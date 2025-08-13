package math

import "math"

func RoundToDecimalPlaces(f float64, decimalPlaces int) float64 {
	factor := math.Pow(10, float64(decimalPlaces))
	return math.Round(f*factor) / factor
}
