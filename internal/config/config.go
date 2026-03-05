package config

import (
	"os"
	"path/filepath"
)

const (
	EnvPrefix = "DATANEXUS_"
)

// GetAPIKey returns the API key for a data source from environment variables.
// Keys follow the pattern DATANEXUS_{SOURCE}_KEY, e.g. DATANEXUS_FRED_KEY.
func GetAPIKey(source string) string {
	return os.Getenv(EnvPrefix + source + "_KEY")
}

// CacheDir returns the path to the disk cache directory.
func CacheDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(os.TempDir(), ".datanexus", "cache")
	}
	return filepath.Join(home, ".datanexus", "cache")
}
