package correlation

import (
	"fmt"
	"math"
	"sort"

	"gonum.org/v1/gonum/stat"
	"gonum.org/v1/gonum/stat/distuv"
)

// CorrelationResult holds the output of a single pairwise correlation.
type CorrelationResult struct {
	Method  string
	R       float64
	PValue  float64
	N       int
	SeriesA string
	SeriesB string
}

// Compute dispatches to the correct correlation method.
func Compute(x, y []float64, method string) (CorrelationResult, error) {
	if len(x) != len(y) {
		return CorrelationResult{}, fmt.Errorf("series length mismatch: %d vs %d", len(x), len(y))
	}
	if len(x) < 3 {
		return CorrelationResult{}, fmt.Errorf("need at least 3 data points, got %d", len(x))
	}

	switch method {
	case "pearson":
		return Pearson(x, y), nil
	case "spearman":
		return Spearman(x, y), nil
	case "kendall":
		return Kendall(x, y), nil
	default:
		return CorrelationResult{}, fmt.Errorf("unknown method %q: use pearson, spearman, or kendall", method)
	}
}

// Pearson computes the Pearson product-moment correlation coefficient.
func Pearson(x, y []float64) CorrelationResult {
	n := len(x)
	r := stat.Correlation(x, y, nil)
	return CorrelationResult{
		Method: "pearson",
		R:      r,
		PValue: pValueFromR(r, n),
		N:      n,
	}
}

// Spearman computes the Spearman rank correlation by applying Pearson to ranked data.
func Spearman(x, y []float64) CorrelationResult {
	rx := rankData(x)
	ry := rankData(y)
	r := stat.Correlation(rx, ry, nil)
	n := len(x)
	return CorrelationResult{
		Method: "spearman",
		R:      r,
		PValue: pValueFromR(r, n),
		N:      n,
	}
}

// Kendall computes Kendall's tau-b correlation coefficient.
func Kendall(x, y []float64) CorrelationResult {
	n := len(x)
	var concordant, discordant, tiedX, tiedY int

	for i := 0; i < n-1; i++ {
		for j := i + 1; j < n; j++ {
			dx := x[i] - x[j]
			dy := y[i] - y[j]

			switch {
			case dx == 0 && dy == 0:
				tiedX++
				tiedY++
			case dx == 0:
				tiedX++
			case dy == 0:
				tiedY++
			case (dx > 0 && dy > 0) || (dx < 0 && dy < 0):
				concordant++
			default:
				discordant++
			}
		}
	}

	nPairs := n * (n - 1) / 2
	denom := math.Sqrt(float64(nPairs-tiedX) * float64(nPairs-tiedY))

	var tau float64
	if denom == 0 {
		tau = 0
	} else {
		tau = float64(concordant-discordant) / denom
	}

	// Normal approximation for p-value (valid for n > 10)
	var pval float64
	if n > 10 {
		variance := float64(2*(2*n+5)) / float64(9*n*(n-1))
		z := tau / math.Sqrt(variance)
		normal := distuv.Normal{Mu: 0, Sigma: 1}
		pval = 2 * (1 - normal.CDF(math.Abs(z)))
	} else {
		pval = math.NaN()
	}

	return CorrelationResult{
		Method: "kendall",
		R:      tau,
		PValue: pval,
		N:      n,
	}
}

// pValueFromR computes a two-tailed p-value from a correlation coefficient
// using the t-distribution with n-2 degrees of freedom.
func pValueFromR(r float64, n int) float64 {
	if n <= 2 {
		return math.NaN()
	}
	df := float64(n - 2)
	r2 := r * r
	if r2 >= 1 {
		return 0
	}
	t := r * math.Sqrt(df/(1-r2))
	tdist := distuv.StudentsT{Mu: 0, Sigma: 1, Nu: df}
	return 2 * (1 - tdist.CDF(math.Abs(t)))
}

// rankData assigns ranks to values with averaged ties.
func rankData(x []float64) []float64 {
	n := len(x)
	type indexedValue struct {
		val float64
		idx int
	}

	iv := make([]indexedValue, n)
	for i, v := range x {
		iv[i] = indexedValue{val: v, idx: i}
	}
	sort.Slice(iv, func(i, j int) bool {
		return iv[i].val < iv[j].val
	})

	ranks := make([]float64, n)
	i := 0
	for i < n {
		j := i
		for j < n && iv[j].val == iv[i].val {
			j++
		}
		avgRank := float64(i+j-1)/2.0 + 1.0
		for k := i; k < j; k++ {
			ranks[iv[k].idx] = avgRank
		}
		i = j
	}
	return ranks
}
