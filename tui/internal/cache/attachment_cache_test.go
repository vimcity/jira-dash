package cache

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHashDeterministic(t *testing.T) {
	data := []byte("hello")
	h1 := Hash(data)
	h2 := Hash(data)
	if h1 != h2 {
		t.Fatalf("Hash not deterministic: %s vs %s", h1, h2)
	}
	if len(h1) != 64 {
		t.Fatalf("Hash length unexpected: %d", len(h1))
	}
}

func TestHashDifferentData(t *testing.T) {
	h1 := Hash([]byte("a"))
	h2 := Hash([]byte("b"))
	if h1 == h2 {
		t.Fatal("Different data produced same hash")
	}
}

func TestFilename(t *testing.T) {
	tests := []struct {
		mime  string
		ext   string
	}{
		{"image/png", "png"},
		{"image/jpeg", "jpg"},
		{"image/gif", "gif"},
		{"image/webp", "webp"},
		{"image/svg+xml", "svg"},
		{"image/bmp", "bmp"},
		{"application/octet-stream", "bin"},
	}
	for _, tc := range tests {
		fn := Filename("abc123", tc.mime)
		if !strings.HasSuffix(fn, "."+tc.ext) {
			t.Errorf("Filename for %q: got %s, want suffix .%s", tc.mime, fn, tc.ext)
		}
	}
}

func TestStoreAndRead(t *testing.T) {
	dir := t.TempDir()
	c := New(dir)

	hash := Hash([]byte("test data"))
	mime := "text/plain" // not an image, but tests the logic
	data := []byte("hello world")

	err := c.Store(hash, mime, data)
	if err != nil {
		t.Fatalf("Store failed: %v", err)
	}

	if !c.Cached(hash, mime) {
		t.Fatal("Cached() returned false after Store")
	}

	path := c.Path(hash, mime)
	_, err = os.Stat(path)
	if err != nil {
		t.Fatalf("File not found at %s: %v", path, err)
	}
}

func TestCachedURL(t *testing.T) {
	dir := t.TempDir()
	c := New(dir)

	hash := Hash([]byte("foo"))
	mime := "image/png"
	c.Store(hash, mime, []byte{})

	url := c.CachedURL(hash, mime)
	expectedBase := "file://" + filepath.Join(dir, hash+".png")
	if url != expectedBase {
		t.Errorf("CachedURL: got %s, want %s", url, expectedBase)
	}
}

func TestDeduplication(t *testing.T) {
	dir := t.TempDir()
	c := New(dir)

	hash := Hash([]byte("same content"))
	mime := "image/png"
	c.Store(hash, mime, []byte("same content"))

	cachedPath := c.Path(hash, mime)
	_, err := os.Stat(cachedPath)
	if err != nil {
		t.Fatal("Dedup test: file not found")
	}

	// Store same data again — should not create a second file
	err = c.Store(hash, mime, []byte("same content"))
	if err != nil {
		t.Fatalf("Second store failed: %v", err)
	}

	// Single file should exist
	count := 0
	filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			count++
		}
		return nil
	})
	if count != 1 {
		t.Errorf("Expected 1 file after dedup, got %d", count)
	}
}
