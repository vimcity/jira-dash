package api

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

/*
CACHE SYSTEM

This file implements disk-based caching for API responses.
When data is loaded from Jira, we save it to disk.
On next startup, we load from disk immediately while fetching fresh data.

This provides instant startup even with slow network - "stale-while-revalidate" pattern.
*/

// Cache directory location - follows XDG Base Directory spec
func getCacheDir() (string, error) {
	// Use XDG_CACHE_HOME if set, otherwise ~/.cache
	cacheHome := os.Getenv("XDG_CACHE_HOME")
	if cacheHome == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		cacheHome = filepath.Join(homeDir, ".cache")
	}

	// Create our app-specific cache directory
	cacheDir := filepath.Join(cacheHome, "jira-tui")
	err := os.MkdirAll(cacheDir, 0755)
	if err != nil {
		return "", err
	}

	return cacheDir, nil
}

// CachedData wraps the actual data with metadata
type CachedData struct {
	Timestamp time.Time   `json:"timestamp"` // When this was cached
	Data      interface{} `json:"data"`      // The actual cached data
}

// SaveCache saves data to a cache file
// name: cache file name (e.g., "dashboard", "issues")
// data: the data to cache (will be JSON encoded)
func SaveCache(name string, data interface{}) error {
	cacheDir, err := getCacheDir()
	if err != nil {
		return err // Can't get cache dir, silently fail
	}

	// Wrap data with timestamp
	cached := CachedData{
		Timestamp: time.Now(),
		Data:      data,
	}

	// Encode to JSON
	jsonData, err := json.MarshalIndent(cached, "", "  ")
	if err != nil {
		return err
	}

	// Write to file
	cachePath := filepath.Join(cacheDir, name+".json")
	err = os.WriteFile(cachePath, jsonData, 0644)
	if err != nil {
		return err
	}

	return nil
}

// LoadCache loads data from a cache file
// name: cache file name (e.g., "dashboard", "issues")
// target: pointer to where data should be unmarshaled
// Returns: timestamp of cache, error if any
func LoadCache(name string, target interface{}) (time.Time, error) {
	cacheDir, err := getCacheDir()
	if err != nil {
		return time.Time{}, err
	}

	// Read cache file
	cachePath := filepath.Join(cacheDir, name+".json")
	jsonData, err := os.ReadFile(cachePath)
	if err != nil {
		// File doesn't exist or can't be read - not an error, just no cache
		return time.Time{}, err
	}

	// Decode JSON
	var cached CachedData
	err = json.Unmarshal(jsonData, &cached)
	if err != nil {
		return time.Time{}, err
	}

	// Unmarshal the data field into target
	// This is a bit tricky - we need to marshal then unmarshal again
	dataJSON, err := json.Marshal(cached.Data)
	if err != nil {
		return time.Time{}, err
	}

	err = json.Unmarshal(dataJSON, target)
	if err != nil {
		return time.Time{}, err
	}

	return cached.Timestamp, nil
}

// GetCacheAge returns how old the cache is
// Returns 0 if cache doesn't exist or can't be read
func GetCacheAge(name string) time.Duration {
	timestamp, err := GetCacheTimestamp(name)
	if err != nil {
		return 0
	}
	return time.Since(timestamp)
}

// GetCacheTimestamp returns when the cache was created
func GetCacheTimestamp(name string) (time.Time, error) {
	cacheDir, err := getCacheDir()
	if err != nil {
		return time.Time{}, err
	}

	cachePath := filepath.Join(cacheDir, name+".json")
	jsonData, err := os.ReadFile(cachePath)
	if err != nil {
		return time.Time{}, err
	}

	var cached CachedData
	err = json.Unmarshal(jsonData, &cached)
	if err != nil {
		return time.Time{}, err
	}

	return cached.Timestamp, nil
}

// ClearCache removes a cache file
func ClearCache(name string) error {
	cacheDir, err := getCacheDir()
	if err != nil {
		return err
	}

	cachePath := filepath.Join(cacheDir, name+".json")
	err = os.Remove(cachePath)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	return nil
}

// ClearAllCaches removes all cache files
func ClearAllCaches() error {
	cacheDir, err := getCacheDir()
	if err != nil {
		return err
	}

	// Remove the entire cache directory
	err = os.RemoveAll(cacheDir)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	return nil
}
