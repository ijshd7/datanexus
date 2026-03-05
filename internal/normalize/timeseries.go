package normalize

import (
	"math"
	"time"
)

// Frequency represents the time granularity of a dataset.
type Frequency int

const (
	Daily Frequency = iota
	Weekly
	Monthly
	Quarterly
	Yearly
)

func (f Frequency) String() string {
	switch f {
	case Daily:
		return "daily"
	case Weekly:
		return "weekly"
	case Monthly:
		return "monthly"
	case Quarterly:
		return "quarterly"
	case Yearly:
		return "yearly"
	default:
		return "unknown"
	}
}

// DataPoint is a single time-value pair.
type DataPoint struct {
	Time  time.Time
	Value float64
}

// TimeSeries is the universal data structure for all fetched data.
type TimeSeries struct {
	Name      string
	SourceID  string
	DatasetID string
	Units     string
	Points    []DataPoint
}

// FullID returns "source:dataset".
func (ts *TimeSeries) FullID() string {
	return ts.SourceID + ":" + ts.DatasetID
}

// Len returns the number of data points.
func (ts *TimeSeries) Len() int {
	return len(ts.Points)
}

// Values extracts just the float64 values from the time series.
func (ts *TimeSeries) Values() []float64 {
	vals := make([]float64, len(ts.Points))
	for i, p := range ts.Points {
		vals[i] = p.Value
	}
	return vals
}

// Times extracts just the timestamps from the time series.
func (ts *TimeSeries) Times() []time.Time {
	times := make([]time.Time, len(ts.Points))
	for i, p := range ts.Points {
		times[i] = p.Time
	}
	return times
}

// TimeRange returns the earliest and latest timestamps.
func (ts *TimeSeries) TimeRange() (start, end time.Time) {
	if len(ts.Points) == 0 {
		return time.Time{}, time.Time{}
	}
	return ts.Points[0].Time, ts.Points[len(ts.Points)-1].Time
}

// DetectFrequency guesses the frequency based on the median gap between points.
func (ts *TimeSeries) DetectFrequency() Frequency {
	if len(ts.Points) < 2 {
		return Yearly
	}

	// Calculate median gap in days
	gaps := make([]float64, len(ts.Points)-1)
	for i := 1; i < len(ts.Points); i++ {
		gaps[i-1] = ts.Points[i].Time.Sub(ts.Points[i-1].Time).Hours() / 24
	}

	// Simple median (sort-free: just use average for robustness)
	var sum float64
	for _, g := range gaps {
		sum += g
	}
	avgDays := sum / float64(len(gaps))

	switch {
	case avgDays < 3:
		return Daily
	case avgDays < 14:
		return Weekly
	case avgDays < 60:
		return Monthly
	case avgDays < 180:
		return Quarterly
	default:
		return Yearly
	}
}

// DropNaN removes data points with NaN values.
func (ts *TimeSeries) DropNaN() *TimeSeries {
	result := &TimeSeries{
		Name:      ts.Name,
		SourceID:  ts.SourceID,
		DatasetID: ts.DatasetID,
		Units:     ts.Units,
	}
	for _, p := range ts.Points {
		if !math.IsNaN(p.Value) {
			result.Points = append(result.Points, p)
		}
	}
	return result
}
