package normalize

import "math"

// ZScore normalizes a series to have mean=0 and stddev=1.
func ZScore(ts *TimeSeries) *TimeSeries {
	vals := ts.Values()
	mean, stddev := meanStdDev(vals)

	result := copyMeta(ts)
	if stddev == 0 {
		for _, p := range ts.Points {
			result.Points = append(result.Points, DataPoint{Time: p.Time, Value: 0})
		}
		return result
	}

	for _, p := range ts.Points {
		result.Points = append(result.Points, DataPoint{
			Time:  p.Time,
			Value: (p.Value - mean) / stddev,
		})
	}
	return result
}

// MinMaxScale normalizes values to [0, 1] range.
func MinMaxScale(ts *TimeSeries) *TimeSeries {
	vals := ts.Values()
	if len(vals) == 0 {
		return copyMeta(ts)
	}
	minVal, maxVal := vals[0], vals[0]
	for _, v := range vals[1:] {
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
	}

	result := copyMeta(ts)
	rangeVal := maxVal - minVal
	if rangeVal == 0 {
		for _, p := range ts.Points {
			result.Points = append(result.Points, DataPoint{Time: p.Time, Value: 0.5})
		}
		return result
	}

	for _, p := range ts.Points {
		result.Points = append(result.Points, DataPoint{
			Time:  p.Time,
			Value: (p.Value - minVal) / rangeVal,
		})
	}
	return result
}

// PercentChange converts absolute values to period-over-period percent change.
func PercentChange(ts *TimeSeries) *TimeSeries {
	result := copyMeta(ts)
	for i := 1; i < len(ts.Points); i++ {
		prev := ts.Points[i-1].Value
		if prev == 0 {
			continue
		}
		result.Points = append(result.Points, DataPoint{
			Time:  ts.Points[i].Time,
			Value: (ts.Points[i].Value - prev) / prev * 100,
		})
	}
	return result
}

func meanStdDev(vals []float64) (mean, stddev float64) {
	n := float64(len(vals))
	for _, v := range vals {
		mean += v
	}
	mean /= n

	var sumSq float64
	for _, v := range vals {
		d := v - mean
		sumSq += d * d
	}
	stddev = math.Sqrt(sumSq / n)
	return
}

func copyMeta(ts *TimeSeries) *TimeSeries {
	return &TimeSeries{
		Name:      ts.Name,
		SourceID:  ts.SourceID,
		DatasetID: ts.DatasetID,
		Units:     ts.Units,
	}
}
