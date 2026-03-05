package correlation

import (
	"fmt"
	"math"
)

// LagResult holds the correlation result at a specific time lag.
type LagResult struct {
	Lag int
	CorrelationResult
}

// LagAnalysis computes correlations at each lag from -maxLag to +maxLag.
// Positive lag means y is shifted forward (y leads x).
// Negative lag means y is shifted backward (x leads y).
func LagAnalysis(x, y []float64, maxLag int, method string) ([]LagResult, error) {
	n := len(x)
	if n != len(y) {
		return nil, fmt.Errorf("series length mismatch: %d vs %d", n, len(y))
	}
	if maxLag <= 0 {
		return nil, fmt.Errorf("maxLag must be positive, got %d", maxLag)
	}
	if maxLag >= n {
		return nil, fmt.Errorf("maxLag (%d) must be less than series length (%d)", maxLag, n)
	}

	results := make([]LagResult, 0, 2*maxLag+1)

	for lag := -maxLag; lag <= maxLag; lag++ {
		var xSlice, ySlice []float64
		if lag >= 0 {
			xSlice = x[:n-lag]
			ySlice = y[lag:]
		} else {
			offset := -lag
			xSlice = x[offset:]
			ySlice = y[:n-offset]
		}

		if len(xSlice) < 3 {
			continue
		}

		res, err := Compute(xSlice, ySlice, method)
		if err != nil {
			continue
		}

		results = append(results, LagResult{
			Lag:               lag,
			CorrelationResult: res,
		})
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("no valid lag results produced")
	}

	return results, nil
}

// BestLag returns the lag result with the highest absolute correlation.
func BestLag(results []LagResult) LagResult {
	best := results[0]
	for _, r := range results[1:] {
		if math.Abs(r.R) > math.Abs(best.R) {
			best = r
		}
	}
	return best
}
