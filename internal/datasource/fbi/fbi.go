package fbi

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"net/url"

	"github.com/ijshd7/datanexus/internal/client"
	"github.com/ijshd7/datanexus/internal/config"
	"github.com/ijshd7/datanexus/internal/datasource"
	"github.com/ijshd7/datanexus/internal/normalize"
)

const baseURL = "https://api.usa.gov/crime/fbi/sapi/"

type crimeSeries struct {
	id          string
	name        string
	description string
}

var catalog = []crimeSeries{
	{"violent_crime", "Violent Crime", "Total violent crime (murder, rape, robbery, aggravated assault)"},
	{"homicide", "Homicide", "Murder and nonnegligent manslaughter"},
	{"robbery", "Robbery", "Robbery offenses"},
	{"aggravated_assault", "Aggravated Assault", "Aggravated assault offenses"},
	{"property_crime", "Property Crime", "Total property crime (burglary, larceny, motor vehicle theft)"},
	{"burglary", "Burglary", "Burglary offenses"},
	{"larceny", "Larceny", "Larceny-theft offenses"},
	{"motor_vehicle_theft", "Motor Vehicle Theft", "Motor vehicle theft offenses"},
	{"arson", "Arson", "Arson offenses"},
	{"population", "Population", "National population estimate"},
}

// FBI implements the DataSource interface for FBI Uniform Crime Reporting data.
type FBI struct {
	client *client.RateLimitedClient
	apiKey string
}

// New creates a new FBI UCR data source.
func New() *FBI {
	return &FBI{
		client: client.NewRateLimitedClient(baseURL, 2, 3),
		apiKey: config.GetAPIKey("FBI"),
	}
}

func (f *FBI) Name() string        { return "FBI UCR" }
func (f *FBI) ID() string           { return "fbi" }
func (f *FBI) RequiresAPIKey() bool  { return true }
func (f *FBI) IsConfigured() bool    { return f.apiKey != "" }

// Search returns crime statistic series matching the query from the curated catalog.
func (f *FBI) Search(_ context.Context, query string) ([]datasource.DatasetMeta, error) {
	if !f.IsConfigured() {
		return nil, fmt.Errorf("FBI API key not set. Run: export DATANEXUS_FBI_KEY=your_key")
	}

	q := strings.ToLower(query)
	var results []datasource.DatasetMeta
	for _, cs := range catalog {
		if strings.Contains(strings.ToLower(cs.name), q) ||
			strings.Contains(strings.ToLower(cs.description), q) ||
			strings.EqualFold(cs.id, query) {
			results = append(results, datasource.DatasetMeta{
				ID:          cs.id,
				SourceID:    "fbi",
				Name:        cs.name,
				Description: cs.description,
				Frequency:   "yearly",
				Units:       "count",
			})
		}
	}

	if len(results) == 0 && q == "" {
		for _, cs := range catalog {
			results = append(results, datasource.DatasetMeta{
				ID:          cs.id,
				SourceID:    "fbi",
				Name:        cs.name,
				Description: cs.description,
				Frequency:   "yearly",
				Units:       "count",
			})
		}
	}

	return results, nil
}

// Fetch retrieves yearly national crime estimates for a specific crime type.
func (f *FBI) Fetch(ctx context.Context, datasetID string, start, end time.Time) (*normalize.TimeSeries, error) {
	if !f.IsConfigured() {
		return nil, fmt.Errorf("FBI API key not set. Run: export DATANEXUS_FBI_KEY=your_key")
	}

	var cs *crimeSeries
	for i := range catalog {
		if catalog[i].id == datasetID {
			cs = &catalog[i]
			break
		}
	}
	if cs == nil {
		return nil, fmt.Errorf("unknown FBI dataset %q; use 'datanexus search crime' to see available series", datasetID)
	}

	path := fmt.Sprintf("api/estimates/national/%d/%d", start.Year(), end.Year())
	params := url.Values{
		"API_KEY": {f.apiKey},
	}

	cacheKey := fmt.Sprintf("fbi:fetch:%s:%d:%d", datasetID, start.Year(), end.Year())
	data := client.CacheGet(cacheKey)
	if data == nil {
		var err error
		data, err = f.client.Get(ctx, path, params)
		if err != nil {
			return nil, fmt.Errorf("fetching FBI estimates: %w", err)
		}
		client.CacheSet(cacheKey, data, 24*time.Hour)
	}

	var estimates []map[string]interface{}
	if err := json.Unmarshal(data, &estimates); err != nil {
		return nil, fmt.Errorf("parsing FBI estimates: %w", err)
	}

	ts := &normalize.TimeSeries{
		Name:      cs.name,
		SourceID:  "fbi",
		DatasetID: datasetID,
		Units:     "count",
	}

	for _, est := range estimates {
		yearVal, ok := est["year"]
		if !ok {
			continue
		}
		year, ok := toInt(yearVal)
		if !ok {
			continue
		}

		val, ok := est[datasetID]
		if !ok {
			continue
		}
		fval, ok := toFloat(val)
		if !ok {
			continue
		}

		ts.Points = append(ts.Points, normalize.DataPoint{
			Time:  time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC),
			Value: fval,
		})
	}

	sort.Slice(ts.Points, func(i, j int) bool {
		return ts.Points[i].Time.Before(ts.Points[j].Time)
	})

	if len(ts.Points) == 0 {
		return nil, fmt.Errorf("no data returned for FBI %s in range %d-%d", datasetID, start.Year(), end.Year())
	}

	return ts, nil
}

func toFloat(v interface{}) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}

func toInt(v interface{}) (int, bool) {
	switch n := v.(type) {
	case float64:
		return int(n), true
	case int:
		return n, true
	case json.Number:
		i, err := n.Int64()
		return int(i), err == nil
	default:
		return 0, false
	}
}
