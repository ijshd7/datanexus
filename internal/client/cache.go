package client

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/ijshd7/datanexus/internal/config"
)

type cacheEntry struct {
	Data      []byte    `json:"data"`
	ExpiresAt time.Time `json:"expires_at"`
}

// CacheGet retrieves a cached response by key. Returns nil if not found or expired.
func CacheGet(key string) []byte {
	path := cachePath(key)
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}

	var entry cacheEntry
	if err := json.Unmarshal(raw, &entry); err != nil {
		return nil
	}

	if time.Now().After(entry.ExpiresAt) {
		os.Remove(path)
		return nil
	}

	return entry.Data
}

// CacheSet stores a response with the given TTL.
func CacheSet(key string, data []byte, ttl time.Duration) error {
	dir := config.CacheDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("creating cache dir: %w", err)
	}

	entry := cacheEntry{
		Data:      data,
		ExpiresAt: time.Now().Add(ttl),
	}

	raw, err := json.Marshal(entry)
	if err != nil {
		return err
	}

	return os.WriteFile(cachePath(key), raw, 0644)
}

func cachePath(key string) string {
	hash := sha256.Sum256([]byte(key))
	return filepath.Join(config.CacheDir(), hex.EncodeToString(hash[:])+".json")
}
