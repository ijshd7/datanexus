package datasource

import (
	"context"
	"time"

	"github.com/ijshd7/datanexus/internal/normalize"
)

// DataSource is the interface every data connector must implement.
type DataSource interface {
	// Name returns the human-readable source name (e.g., "FRED").
	Name() string

	// ID returns the machine identifier (e.g., "fred").
	ID() string

	// Search finds datasets matching a query string.
	Search(ctx context.Context, query string) ([]DatasetMeta, error)

	// Fetch retrieves time-series data for a specific dataset ID within the given time range.
	Fetch(ctx context.Context, datasetID string, start, end time.Time) (*normalize.TimeSeries, error)

	// RequiresAPIKey returns true if this source needs an API key.
	RequiresAPIKey() bool

	// IsConfigured returns true if the API key (if required) is set.
	IsConfigured() bool
}
