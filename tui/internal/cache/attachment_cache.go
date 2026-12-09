// Package cache handles local disk caching for Jira attachments.
// Attachments are stored by SHA-256 hash of their content, so duplicates
// are deduplicated and stale reads never occur.
package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
)

// AttachmentCache provides on-disk caching for attachment downloads.
type AttachmentCache struct {
	rootDir string
}

// New creates a cache rooted at dir (e.g. ~/.cache/jira-tui/attachments).
func New(dir string) *AttachmentCache {
	if dir == "" {
		dir = defaultDir()
	}
	return &AttachmentCache{rootDir: dir}
}

func defaultDir() string {
	home, _ := os.UserHomeDir()
	if home == "" {
		home = "."
	}
	return filepath.Join(home, ".cache", "jira-tui", "attachments")
}

// EnsureDir creates the cache directory tree if it doesn't exist.
func (c *AttachmentCache) EnsureDir() error {
	return os.MkdirAll(c.rootDir, 0755)
}

// Hash computes the SHA-256 hex digest for the given data.
func Hash(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// Filename returns the stable filename for a content hash, using the MIME
// type's extension when known (PNG, JPG, GIF, etc.).
func Filename(hash string, mimeType string) string {
	ext := mimeTypeToExt(mimeType)
	return hash + "." + ext
}

// Path returns the full filesystem path for a given content hash and MIME type.
func (c *AttachmentCache) Path(hash string, mimeType string) string {
	return filepath.Join(c.rootDir, Filename(hash, mimeType))
}

// Cached returns true if the cache entry exists on disk.
func (c *AttachmentCache) Cached(hash string, mimeType string) bool {
	_, err := os.Stat(c.Path(hash, mimeType))
	return err == nil
}

// Store writes data to the cache. It creates the directory tree if needed.
func (c *AttachmentCache) Store(hash string, mimeType string, data []byte) error {
	if err := c.EnsureDir(); err != nil {
		return err
	}
	return os.WriteFile(c.Path(hash, mimeType), data, 0644)
}

// CachedURL returns a file:// URL pointing to the cached file.
// Only call when Cached() is true.
func (c *AttachmentCache) CachedURL(hash string, mimeType string) string {
	p := c.Path(hash, mimeType)
	return "file://" + p
}

// mimeTypeToExt maps common image MIME types to file extensions.
func mimeTypeToExt(mimeType string) string {
	switch mimeType {
	case "image/png":
		return "png"
	case "image/jpeg", "image/jpg":
		return "jpg"
	case "image/gif":
		return "gif"
	case "image/webp":
		return "webp"
	case "image/svg+xml":
		return "svg"
	case "image/bmp":
		return "bmp"
	default:
		return "bin"
	}
}
