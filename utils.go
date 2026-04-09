package main

import (
	"math"
)

func normalizeWithMax(elems []float64, maxElem float64) {
	for i := range elems {
		elems[i] /= maxElem
	}
}

func avg(elems []float64) float64 {
	n := 0.
	M := 0.

	for i := range elems {
		n++
		M += (elems[i] - M) / n
	}

	return M
}

func welford(elems []float64) float64 {
	n := 0.
	M := 0.
	sqrDiff := 0.

	for i := range elems {
		n++
		Mprev := M
		M += (elems[i] - M) / n
		sqrDiff += (elems[i] - Mprev) * (elems[i] - M)
	}

	return math.Sqrt(sqrDiff / n)
}
