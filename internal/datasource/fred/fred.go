package fred

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"sort"
	"strconv"
	"time"

	"github.com/ijshd7/datanexus/internal/client"
	"github.com/ijshd7/datanexus/internal/config"
	"github.com/ijshd7/datanexus/internal/datasource"
	"github.com/ijshd7/datanexus/internal/normalize"
)

const baseURL = "https://api.stlouisfed.org/fred/"

// Fred implements the DataSource interface for Federal Reserve Economic Data.
type Fred struct {
	client *client.RateLimitedClient
	apiKey string
}

// New creates a new FRED data source.
func New() *Fred {
	return &Fred{
		client: client.NewRateLimitedClient(baseURL, 2, 3), // 120/min = 2/sec
		apiKey: config.GetAPIKey("FRED"),
	}
}

func (f *Fred) Name() string        { return "FRED" }
func (f *Fred) ID() string           { return "fred" }
func (f *Fred) RequiresAPIKey() bool  { return true }
func (f *Fred) IsConfigured() bool    { return f.apiKey != "" }

// Search finds FRED series matching a query.
func (f *Fred) Search(ctx context.Context, query string) ([]datasource.DatasetMeta, error) {
	if !f.IsConfigured() {
		return nil, fmt.Errorf("FRED API key not set. Run: export DATANEXUS_FRED_KEY=your_key")
	}

	params := url.Values{
		"api_key":     {f.apiKey},
		"search_text": {query},
		"file_type":   {"json"},
		"limit":       {"20"},
	}

	cacheKey := "fred:search:" + query
	data := client.CacheGet(cacheKey)
	if data == nil {
		var err error
		data, err = f.client.Get(ctx, "series/search", params)
		if err != nil {
			return nil, fmt.Errorf("searching FRED: %w", err)
		}
		client.CacheSet(cacheKey, data, 24*time.Hour)
	}

	var resp struct {
		Seriess []struct {
			ID                string `json:"id"`
			Title             string `json:"title"`
			Notes             string `json:"notes"`
			Frequency         string `json:"frequency"`
			Units             string `json:"units"`
			ObservationStart  string `json:"observation_start"`
			ObservationEnd    string `json:"observation_end"`
		} `json:"seriess"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parsing FRED search results: %w", err)
	}

	results := make([]datasource.DatasetMeta, 0, len(resp.Seriess))
	for _, s := range resp.Seriess {
		desc := s.Notes
		if len(desc) > 200 {
			desc = desc[:200] + "..."
		}
		freq := normalizeFrequency(s.Frequency)
		startDate, _ := time.Parse("2006-01-02", s.ObservationStart)
		endDate, _ := time.Parse("2006-01-02", s.ObservationEnd)

		results = append(results, datasource.DatasetMeta{
			ID:          s.ID,
			SourceID:    "fred",
			Name:        s.Title,
			Description: desc,
			Frequency:   freq,
			Units:       s.Units,
			StartDate:   startDate,
			EndDate:     endDate,
		})
	}

	return results, nil
}

// Fetch retrieves time-series observations for a FRED series.
func (f *Fred) Fetch(ctx context.Context, datasetID string, start, end time.Time) (*normalize.TimeSeries, error) {
	if !f.IsConfigured() {
		return nil, fmt.Errorf("FRED API key not set. Run: export DATANEXUS_FRED_KEY=your_key")
	}

	params := url.Values{
		"api_key":           {f.apiKey},
		"series_id":         {datasetID},
		"file_type":         {"json"},
		"observation_start": {start.Format("2006-01-02")},
		"observation_end":   {end.Format("2006-01-02")},
	}

	cacheKey := fmt.Sprintf("fred:fetch:%s:%s:%s", datasetID, start.Format("2006"), end.Format("2006"))
	data := client.CacheGet(cacheKey)
	if data == nil {
		var err error
		data, err = f.client.Get(ctx, "series/observations", params)
		if err != nil {
			return nil, fmt.Errorf("fetching FRED series %s: %w", datasetID, err)
		}
		client.CacheSet(cacheKey, data, 24*time.Hour)
	}

	var resp struct {
		Observations []struct {
			Date  string `json:"date"`
			Value string `json:"value"`
		} `json:"observations"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parsing FRED observations: %w", err)
	}

	ts := &normalize.TimeSeries{
		Name:      datasetID,
		SourceID:  "fred",
		DatasetID: datasetID,
	}

	for _, obs := range resp.Observations {
		// FRED uses "." for missing values
		if obs.Value == "." {
			continue
		}
		val, err := strconv.ParseFloat(obs.Value, 64)
		if err != nil || math.IsNaN(val) {
			continue
		}
		t, err := time.Parse("2006-01-02", obs.Date)
		if err != nil {
			continue
		}
		ts.Points = append(ts.Points, normalize.DataPoint{
			Time:  t,
			Value: val,
		})
	}

	sort.Slice(ts.Points, func(i, j int) bool {
		return ts.Points[i].Time.Before(ts.Points[j].Time)
	})

	if len(ts.Points) == 0 {
		return nil, fmt.Errorf("no data returned for FRED series %s", datasetID)
	}

	// Fetch series info for the name
	infoParams := url.Values{
		"api_key":   {f.apiKey},
		"series_id": {datasetID},
		"file_type": {"json"},
	}
	if infoData, err := f.client.Get(ctx, "series", infoParams); err == nil {
		var infoResp struct {
			Seriess []struct {
				Title string `json:"title"`
				Units string `json:"units"`
			} `json:"seriess"`
		}
		if json.Unmarshal(infoData, &infoResp) == nil && len(infoResp.Seriess) > 0 {
			ts.Name = infoResp.Seriess[0].Title
			ts.Units = infoResp.Seriess[0].Units
		}
	}

	return ts, nil
}

func normalizeFrequency(freq string) string {
	switch freq {
	case "Daily":
		return "daily"
	case "Weekly":
		return "weekly"
	case "Monthly":
		return "monthly"
	case "Quarterly":
		return "quarterly"
	case "Annual", "Annually":
		return "yearly"
	default:
		return freq
	}
}
