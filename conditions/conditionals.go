// Package conditions provides examples of comparisons and if statements in Go.
package conditions

import "math"

func compare(x int, y int) bool {
	return x > y
}

// DoCompare reports whether x is greater than y.
func DoCompare(x, y int) bool {
	return compare(x, y)
}

// CheckLimit returns x raised to the power n, along with lim.
func CheckLimit(x, n, lim float64) (float64, float64) {
	if v := math.Pow(x, n); v < lim {
		return v, lim
	} else {
		return v, lim
	}
}
