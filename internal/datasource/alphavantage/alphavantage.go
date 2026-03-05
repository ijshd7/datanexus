package alphavantage

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"time"

	"github.com/ijshd7/datanexus/internal/client"
	"github.com/ijshd7/datanexus/internal/config"
	"github.com/ijshd7/datanexus/internal/datasource"
	"github.com/ijshd7/datanexus/internal/normalize"
)

const baseURL = "https://www.alphavantage.co/"

// AlphaVantage implements the DataSource interface for stock market data.
type AlphaVantage struct {
	client *client.RateLimitedClient
	apiKey string
}

// New creates a new Alpha Vantage data source.
func New() *AlphaVantage {
	return &AlphaVantage{
		client: client.NewRateLimitedClient(baseURL, 0.08, 3), // ~5/min free tier
		apiKey: config.GetAPIKey("ALPHAVANTAGE"),
	}
}

func (a *AlphaVantage) Name() string        { return "Alpha Vantage" }
func (a *AlphaVantage) ID() string           { return "alphavantage" }
func (a *AlphaVantage) RequiresAPIKey() bool  { return true }
func (a *AlphaVantage) IsConfigured() bool    { return a.apiKey != "" }

// Search finds stock symbols matching a query.
func (a *AlphaVantage) Search(ctx context.Context, query string) ([]datasource.DatasetMeta, error) {
	if !a.IsConfigured() {
		return nil, fmt.Errorf("Alpha Vantage API key not set. Run: export DATANEXUS_ALPHAVANTAGE_KEY=your_key")
	}

	params := url.Values{
		"function": {"SYMBOL_SEARCH"},
		"keywords": {query},
		"apikey":   {a.apiKey},
	}

	cacheKey := "alphavantage:search:" + query
	data := client.CacheGet(cacheKey)
	if data == nil {
		var err error
		data, err = a.client.Get(ctx, "query", params)
		if err != nil {
			return nil, fmt.Errorf("searching Alpha Vantage: %w", err)
		}
		client.CacheSet(cacheKey, data, 24*time.Hour)
	}

	var resp struct {
		BestMatches []struct {
			Symbol   string `json:"1. symbol"`
			Name     string `json:"2. name"`
			Type     string `json:"3. type"`
			Region   string `json:"4. region"`
			Currency string `json:"8. currency"`
		} `json:"bestMatches"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parsing Alpha Vantage search results: %w", err)
	}

	results := make([]datasource.DatasetMeta, 0, len(resp.BestMatches))
	for _, m := range resp.BestMatches {
		desc := fmt.Sprintf("%s (%s, %s)", m.Type, m.Region, m.Currency)
		results = append(results, datasource.DatasetMeta{
			ID:          m.Symbol,
			SourceID:    "alphavantage",
			Name:        m.Name,
			Description: desc,
			Frequency:   "monthly",
			Units:       m.Currency,
		})
	}

	return results, nil
}

// Fetch retrieves monthly stock price data for a symbol.
func (a *AlphaVantage) Fetch(ctx context.Context, datasetID string, start, end time.Time) (*normalize.TimeSeries, error) {
	if !a.IsConfigured() {
		return nil, fmt.Errorf("Alpha Vantage API key not set. Run: export DATANEXUS_ALPHAVANTAGE_KEY=your_key")
	}

	params := url.Values{
		"function": {"TIME_SERIES_MONTHLY"},
		"symbol":   {datasetID},
		"apikey":   {a.apiKey},
	}

	cacheKey := fmt.Sprintf("alphavantage:fetch:%s", datasetID)
	data := client.CacheGet(cacheKey)
	if data == nil {
		var err error
		data, err = a.client.Get(ctx, "query", params)
		if err != nil {
			return nil, fmt.Errorf("fetching Alpha Vantage %s: %w", datasetID, err)
		}
		client.CacheSet(cacheKey, data, 24*time.Hour)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parsing Alpha Vantage response: %w", err)
	}

	seriesData, ok := raw["Monthly Time Series"]
	if !ok {
		return nil, fmt.Errorf("no monthly time series data in Alpha Vantage response for %s (check symbol or API limits)", datasetID)
	}

	var entries map[string]struct {
		Close string `json:"4. close"`
	}
	if err := json.Unmarshal(seriesData, &entries); err != nil {
		return nil, fmt.Errorf("parsing Alpha Vantage time series: %w", err)
	}

	ts := &normalize.TimeSeries{
		Name:      datasetID,
		SourceID:  "alphavantage",
		DatasetID: datasetID,
		Units:     "USD",
	}

	for dateStr, entry := range entries {
		t, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			continue
		}
		if t.Before(start) || t.After(end) {
			continue
		}
		val, err := strconv.ParseFloat(entry.Close, 64)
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
		return nil, fmt.Errorf("no data returned for Alpha Vantage symbol %s", datasetID)
	}

	// Use metadata to set a better name
	if metaRaw, ok := raw["Meta Data"]; ok {
		var meta struct {
			Info   string `json:"1. Information"`
			Symbol string `json:"2. Symbol"`
		}
		if json.Unmarshal(metaRaw, &meta) == nil && meta.Symbol != "" {
			ts.Name = meta.Symbol + " (Monthly Close)"
		}
	}

	return ts, nil
}
