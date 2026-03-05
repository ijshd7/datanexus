package normalize

import (
	"fmt"
	"time"
)

// AlignPair aligns two time series to a common time axis.
// Resamples both to the coarser frequency, then intersects date ranges.
func AlignPair(a, b *TimeSeries) (*TimeSeries, *TimeSeries, error) {
	aligned, err := AlignMultiple([]*TimeSeries{a, b})
	if err != nil {
		return nil, nil, err
	}
	return aligned[0], aligned[1], nil
}

// AlignMultiple aligns N time series to a common time axis.
func AlignMultiple(series []*TimeSeries) ([]*TimeSeries, error) {
	if len(series) < 2 {
		return series, nil
	}

	// Find the coarsest frequency
	coarsest := Daily
	for _, ts := range series {
		freq := ts.DetectFrequency()
		if freq > coarsest {
			coarsest = freq
		}
	}

	// Resample all to the coarsest frequency
	resampled := make([]*TimeSeries, len(series))
	for i, ts := range series {
		resampled[i] = Resample(ts, coarsest)
	}

	// Find overlapping time range
	resampled = IntersectTimeRange(resampled)

	// Verify all have the same length
	if len(resampled) > 0 && len(resampled[0].Points) == 0 {
		return nil, fmt.Errorf("no overlapping time range between datasets")
	}

	return resampled, nil
}

// Resample changes the frequency of a time series by downsampling (averaging).
func Resample(ts *TimeSeries, target Frequency) *TimeSeries {
	currentFreq := ts.DetectFrequency()
	if currentFreq == target {
		return ts
	}
	if currentFreq > target {
		// Would need upsampling — just return as-is for now
		return ts
	}

	// Downsample by grouping points into target-frequency buckets and averaging
	result := &TimeSeries{
		Name:      ts.Name,
		SourceID:  ts.SourceID,
		DatasetID: ts.DatasetID,
		Units:     ts.Units,
	}

	buckets := make(map[time.Time][]float64)
	for _, p := range ts.Points {
		key := bucketTime(p.Time, target)
		buckets[key] = append(buckets[key], p.Value)
	}

	for t, vals := range buckets {
		var sum float64
		for _, v := range vals {
			sum += v
		}
		result.Points = append(result.Points, DataPoint{
			Time:  t,
			Value: sum / float64(len(vals)),
		})
	}

	// Sort by time
	sortPoints(result.Points)

	return result
}

// IntersectTimeRange truncates all series to their overlapping date range.
func IntersectTimeRange(series []*TimeSeries) []*TimeSeries {
	if len(series) == 0 {
		return series
	}

	for _, ts := range series {
		if len(ts.Points) == 0 {
			return series
		}
	}

	// Find the latest start and earliest end
	latestStart := series[0].Points[0].Time
	earliestEnd := series[0].Points[len(series[0].Points)-1].Time

	for _, ts := range series[1:] {
		start := ts.Points[0].Time
		end := ts.Points[len(ts.Points)-1].Time
		if start.After(latestStart) {
			latestStart = start
		}
		if end.Before(earliestEnd) {
			earliestEnd = end
		}
	}

	// Truncate each series
	result := make([]*TimeSeries, len(series))
	for i, ts := range series {
		trimmed := &TimeSeries{
			Name:      ts.Name,
			SourceID:  ts.SourceID,
			DatasetID: ts.DatasetID,
			Units:     ts.Units,
		}
		for _, p := range ts.Points {
			if !p.Time.Before(latestStart) && !p.Time.After(earliestEnd) {
				trimmed.Points = append(trimmed.Points, p)
			}
		}
		result[i] = trimmed
	}

	return result
}

// bucketTime rounds a time to the start of its frequency bucket.
func bucketTime(t time.Time, freq Frequency) time.Time {
	switch freq {
	case Yearly:
		return time.Date(t.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
	case Quarterly:
		q := (t.Month()-1)/3*3 + 1
		return time.Date(t.Year(), q, 1, 0, 0, 0, 0, time.UTC)
	case Monthly:
		return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
	case Weekly:
		// Round to Monday
		weekday := int(t.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		monday := t.AddDate(0, 0, -(weekday - 1))
		return time.Date(monday.Year(), monday.Month(), monday.Day(), 0, 0, 0, 0, time.UTC)
	default:
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	}
}

func sortPoints(points []DataPoint) {
	for i := 1; i < len(points); i++ {
		for j := i; j > 0 && points[j].Time.Before(points[j-1].Time); j-- {
			points[j], points[j-1] = points[j-1], points[j]
		}
	}
}
