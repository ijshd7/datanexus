package noaa

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/ijshd7/datanexus/internal/client"
	"github.com/ijshd7/datanexus/internal/config"
	"github.com/ijshd7/datanexus/internal/datasource"
	"github.com/ijshd7/datanexus/internal/normalize"
)

const baseURL = "https://www.ncdc.noaa.gov/cdo-web/api/v2/"

type climateSeries struct {
	id          string
	name        string
	description string
	units       string
}

var catalog = []climateSeries{
	{"TAVG", "Average Temperature", "Monthly average temperature", "°F"},
	{"TMAX", "Maximum Temperature", "Monthly maximum temperature", "°F"},
	{"TMIN", "Minimum Temperature", "Monthly minimum temperature", "°F"},
	{"PRCP", "Precipitation", "Monthly total precipitation", "inches"},
	{"SNOW", "Snowfall", "Monthly total snowfall", "inches"},
	{"AWND", "Average Wind Speed", "Monthly average wind speed", "mph"},
	{"SNWD", "Snow Depth", "Monthly average snow depth", "inches"},
	{"EMXT", "Extreme Maximum Temperature", "Monthly extreme maximum temperature", "°F"},
	{"EMNT", "Extreme Minimum Temperature", "Monthly extreme minimum temperature", "°F"},
}

// NOAA implements the DataSource interface for NOAA Climate Data Online.
type NOAA struct {
	client *client.RateLimitedClient
	apiKey string
}

// New creates a new NOAA data source.
func New() *NOAA {
	n := &NOAA{
		client: client.NewRateLimitedClient(baseURL, 5, 3),
		apiKey: config.GetAPIKey("NOAA"),
	}
	if n.apiKey != "" {
		n.client.SetHeader("token", n.apiKey)
	}
	return n
}

func (n *NOAA) Name() string        { return "NOAA" }
func (n *NOAA) ID() string           { return "noaa" }
func (n *NOAA) RequiresAPIKey() bool  { return true }
func (n *NOAA) IsConfigured() bool    { return n.apiKey != "" }

// Search returns climate variables matching the query from the curated catalog.
func (n *NOAA) Search(_ context.Context, query string) ([]datasource.DatasetMeta, error) {
	if !n.IsConfigured() {
		return nil, fmt.Errorf("NOAA API key not set. Run: export DATANEXUS_NOAA_KEY=your_key")
	}

	q := strings.ToLower(query)
	var results []datasource.DatasetMeta
	for _, cs := range catalog {
		if strings.Contains(strings.ToLower(cs.name), q) ||
			strings.Contains(strings.ToLower(cs.description), q) ||
			strings.EqualFold(cs.id, query) {
			results = append(results, datasource.DatasetMeta{
				ID:          cs.id,
				SourceID:    "noaa",
				Name:        cs.name,
				Description: cs.description,
				Frequency:   "monthly",
				Units:       cs.units,
			})
		}
	}

	if len(results) == 0 && q == "" {
		for _, cs := range catalog {
			results = append(results, datasource.DatasetMeta{
				ID:          cs.id,
				SourceID:    "noaa",
				Name:        cs.name,
				Description: cs.description,
				Frequency:   "monthly",
				Units:       cs.units,
			})
		}
	}

	return results, nil
}

// Fetch retrieves monthly climate data from the GSOM dataset for a US-wide summary.
func (n *NOAA) Fetch(ctx context.Context, datasetID string, start, end time.Time) (*normalize.TimeSeries, error) {
	if !n.IsConfigured() {
		return nil, fmt.Errorf("NOAA API key not set. Run: export DATANEXUS_NOAA_KEY=your_key")
	}

	var cs *climateSeries
	for i := range catalog {
		if catalog[i].id == datasetID {
			cs = &catalog[i]
			break
		}
	}

	ts := &normalize.TimeSeries{
		SourceID:  "noaa",
		DatasetID: datasetID,
	}
	if cs != nil {
		ts.Name = cs.name
		ts.Units = cs.units
	} else {
		ts.Name = datasetID
	}

	// NOAA CDO limits date ranges to 1 year per request, so we paginate by year
	for year := start.Year(); year <= end.Year(); year++ {
		chunkStart := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
		chunkEnd := time.Date(year, 12, 31, 0, 0, 0, 0, time.UTC)
		if chunkStart.Before(start) {
			chunkStart = start
		}
		if chunkEnd.After(end) {
			chunkEnd = end
		}

		params := url.Values{
			"datasetid":  {"GSOM"},
			"datatypeid": {datasetID},
			"locationid": {"FIPS:US"},
			"startdate":  {chunkStart.Format("2006-01-02")},
			"enddate":    {chunkEnd.Format("2006-01-02")},
			"units":      {"standard"},
			"limit":      {"1000"},
		}

		cacheKey := fmt.Sprintf("noaa:fetch:%s:%d", datasetID, year)
		data := client.CacheGet(cacheKey)
		if data == nil {
			var err error
			data, err = n.client.Get(ctx, "data", params)
			if err != nil {
				continue
			}
			client.CacheSet(cacheKey, data, 24*time.Hour)
		}

		var resp struct {
			Results []struct {
				Date  string  `json:"date"`
				Value float64 `json:"value"`
			} `json:"results"`
		}
		if json.Unmarshal(data, &resp) != nil {
			continue
		}

		for _, r := range resp.Results {
			t, err := time.Parse("2006-01-02T15:04:05", r.Date)
			if err != nil {
				t, err = time.Parse("2006-01-02", r.Date)
				if err != nil {
					continue
				}
			}
			ts.Points = append(ts.Points, normalize.DataPoint{
				Time:  t,
				Value: r.Value,
			})
		}
	}

	sort.Slice(ts.Points, func(i, j int) bool {
		return ts.Points[i].Time.Before(ts.Points[j].Time)
	})

	if len(ts.Points) == 0 {
		return nil, fmt.Errorf("no data returned for NOAA %s in range %s to %s",
			datasetID, start.Format("2006-01-02"), end.Format("2006-01-02"))
	}

	return ts, nil
}
