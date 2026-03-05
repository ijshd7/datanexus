package worldbank

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"time"

	"github.com/ijshd7/datanexus/internal/client"
	"github.com/ijshd7/datanexus/internal/datasource"
	"github.com/ijshd7/datanexus/internal/normalize"
)

const baseURL = "https://api.worldbank.org/v2/"

// WorldBank implements the DataSource interface for World Bank Open Data.
type WorldBank struct {
	client *client.RateLimitedClient
}

// New creates a new World Bank data source.
func New() *WorldBank {
	return &WorldBank{
		client: client.NewRateLimitedClient(baseURL, 10, 3),
	}
}

func (w *WorldBank) Name() string        { return "World Bank" }
func (w *WorldBank) ID() string           { return "worldbank" }
func (w *WorldBank) RequiresAPIKey() bool  { return false }
func (w *WorldBank) IsConfigured() bool    { return true }

// Search finds indicators matching a query.
func (w *WorldBank) Search(ctx context.Context, query string) ([]datasource.DatasetMeta, error) {
	params := url.Values{
		"q":       {query},
		"format":  {"json"},
		"per_page": {"20"},
	}

	cacheKey := "worldbank:search:" + query
	data := client.CacheGet(cacheKey)
	if data == nil {
		var err error
		data, err = w.client.Get(ctx, "indicator", params)
		if err != nil {
			return nil, fmt.Errorf("searching World Bank: %w", err)
		}
		client.CacheSet(cacheKey, data, 24*time.Hour)
	}

	// World Bank returns a two-element JSON array: [pagination, data]
	var raw []json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parsing World Bank response: %w", err)
	}
	if len(raw) < 2 {
		return nil, fmt.Errorf("unexpected World Bank response format")
	}

	var indicators []struct {
		ID             string `json:"id"`
		Name           string `json:"name"`
		SourceNote     string `json:"sourceNote"`
		SourceOrg      string `json:"sourceOrganization"`
	}
	if err := json.Unmarshal(raw[1], &indicators); err != nil {
		return nil, fmt.Errorf("parsing World Bank indicators: %w", err)
	}

	results := make([]datasource.DatasetMeta, 0, len(indicators))
	for _, ind := range indicators {
		desc := ind.SourceNote
		if len(desc) > 200 {
			desc = desc[:200] + "..."
		}
		results = append(results, datasource.DatasetMeta{
			ID:          ind.ID,
			SourceID:    "worldbank",
			Name:        ind.Name,
			Description: desc,
			Frequency:   "yearly",
			Units:       "",
		})
	}

	return results, nil
}

// Fetch retrieves time-series data for a World Bank indicator.
func (w *WorldBank) Fetch(ctx context.Context, datasetID string, start, end time.Time) (*normalize.TimeSeries, error) {
	dateRange := fmt.Sprintf("%d:%d", start.Year(), end.Year())
	params := url.Values{
		"format":   {"json"},
		"per_page": {"500"},
		"date":     {dateRange},
	}

	path := fmt.Sprintf("country/US/indicator/%s", datasetID)

	cacheKey := fmt.Sprintf("worldbank:fetch:%s:%s", datasetID, dateRange)
	data := client.CacheGet(cacheKey)
	if data == nil {
		var err error
		data, err = w.client.Get(ctx, path, params)
		if err != nil {
			return nil, fmt.Errorf("fetching World Bank indicator %s: %w", datasetID, err)
		}
		client.CacheSet(cacheKey, data, 24*time.Hour)
	}

	var raw []json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parsing World Bank response: %w", err)
	}
	if len(raw) < 2 {
		return nil, fmt.Errorf("unexpected World Bank response format for %s", datasetID)
	}

	var observations []struct {
		Indicator struct {
			ID    string `json:"id"`
			Value string `json:"value"`
		} `json:"indicator"`
		Date  string   `json:"date"`
		Value *float64 `json:"value"`
	}
	if err := json.Unmarshal(raw[1], &observations); err != nil {
		return nil, fmt.Errorf("parsing World Bank observations: %w", err)
	}

	ts := &normalize.TimeSeries{
		Name:      datasetID,
		SourceID:  "worldbank",
		DatasetID: datasetID,
	}

	for _, obs := range observations {
		if obs.Value == nil {
			continue
		}
		year, err := strconv.Atoi(obs.Date)
		if err != nil {
			continue
		}
		ts.Points = append(ts.Points, normalize.DataPoint{
			Time:  time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC),
			Value: *obs.Value,
		})
		if ts.Name == datasetID && obs.Indicator.Value != "" {
			ts.Name = obs.Indicator.Value
		}
	}

	// Sort ascending by time
	sort.Slice(ts.Points, func(i, j int) bool {
		return ts.Points[i].Time.Before(ts.Points[j].Time)
	})

	if len(ts.Points) == 0 {
		return nil, fmt.Errorf("no data returned for World Bank indicator %s in range %s", datasetID, dateRange)
	}

	return ts, nil
}
