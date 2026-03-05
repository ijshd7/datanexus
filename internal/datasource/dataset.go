package datasource

import (
	"fmt"
	"strings"
	"time"
)

// DatasetMeta holds metadata about a dataset from any source.
type DatasetMeta struct {
	ID          string    // Source-specific identifier (e.g., "GDP" for FRED)
	SourceID    string    // Which source this belongs to ("fred", "worldbank")
	Name        string    // Human-readable name
	Description string    // Longer description
	Frequency   string    // "daily", "monthly", "quarterly", "yearly"
	Units       string    // "USD", "percent", "index", etc.
	StartDate   time.Time // Earliest available data
	EndDate     time.Time // Latest available data
}

// FullID returns "source:dataset" (e.g., "fred:GDP").
func (d DatasetMeta) FullID() string {
	return fmt.Sprintf("%s:%s", d.SourceID, d.ID)
}

// ParseFullID splits "source:dataset" into its parts.
func ParseFullID(fullID string) (sourceID, datasetID string, err error) {
	parts := strings.SplitN(fullID, ":", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("invalid dataset ID %q: expected format source:dataset (e.g. fred:GDP)", fullID)
	}
	return parts[0], parts[1], nil
}
