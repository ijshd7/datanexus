package correlation

import (
	"fmt"

	"github.com/ijshd7/datanexus/internal/normalize"
)

// Matrix holds an NxN pairwise correlation matrix.
type Matrix struct {
	Labels  []string
	Results [][]CorrelationResult
}

// ComputeMatrix computes pairwise correlations across N aligned time series.
func ComputeMatrix(series []*normalize.TimeSeries, method string) (*Matrix, error) {
	if len(series) < 2 {
		return nil, fmt.Errorf("need at least 2 series for a correlation matrix, got %d", len(series))
	}

	aligned, err := normalize.AlignMultiple(series)
	if err != nil {
		return nil, fmt.Errorf("aligning series: %w", err)
	}

	n := len(aligned)
	labels := make([]string, n)
	for i, ts := range aligned {
		labels[i] = ts.FullID()
	}

	results := make([][]CorrelationResult, n)
	for i := range results {
		results[i] = make([]CorrelationResult, n)
	}

	// Diagonal: perfect self-correlation
	for i := 0; i < n; i++ {
		results[i][i] = CorrelationResult{
			Method:  method,
			R:       1.0,
			PValue:  0.0,
			N:       aligned[i].Len(),
			SeriesA: labels[i],
			SeriesB: labels[i],
		}
	}

	// Upper triangle, then mirror
	for i := 0; i < n-1; i++ {
		xVals := aligned[i].Values()
		for j := i + 1; j < n; j++ {
			yVals := aligned[j].Values()
			res, err := Compute(xVals, yVals, method)
			if err != nil {
				return nil, fmt.Errorf("correlating %s vs %s: %w", labels[i], labels[j], err)
			}
			res.SeriesA = labels[i]
			res.SeriesB = labels[j]
			results[i][j] = res

			mirror := res
			mirror.SeriesA = labels[j]
			mirror.SeriesB = labels[i]
			results[j][i] = mirror
		}
	}

	return &Matrix{
		Labels:  labels,
		Results: results,
	}, nil
}
