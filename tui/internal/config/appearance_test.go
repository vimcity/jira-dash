package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func appearanceTestHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "xdg"))
	return home
}

func TestAppearancePath(t *testing.T) {
	home := appearanceTestHome(t)
	path, err := AppearancePath()
	if err != nil || path != filepath.Join(home, "xdg", "jira-tui", "appearance.json") {
		t.Fatalf("XDG path = %q, %v", path, err)
	}
	for _, unset := range []string{"", "  "} {
		t.Setenv("XDG_CONFIG_HOME", unset)
		path, err = AppearancePath()
		if err != nil || path != filepath.Join(home, ".config", "jira-tui", "appearance.json") {
			t.Fatalf("fallback path = %q, %v", path, err)
		}
	}
}

func TestLoadAppearanceMissing(t *testing.T) {
	appearanceTestHome(t)
	got, err := LoadAppearance()
	if err != nil || got != (Appearance{}) {
		t.Fatalf("missing appearance = %#v, %v", got, err)
	}
	path, _ := AppearancePath()
	if _, err := os.Stat(filepath.Dir(path)); !os.IsNotExist(err) {
		t.Fatalf("load created directory or unexpected error: %v", err)
	}
}

func TestAppearanceRoundTrip(t *testing.T) {
	appearanceTestHome(t)
	// Storage intentionally does not validate theme IDs or apply UI overrides.
	t.Setenv("JIRA_TUI_THEME", "runtime-override")
	for _, theme := range []string{"catppuccin-frappe", "catppuccin-latte", "unknown-theme", ""} {
		want := Appearance{Theme: theme}
		if err := SaveAppearance(want); err != nil {
			t.Fatal(err)
		}
		got, err := LoadAppearance()
		if err != nil || got != want {
			t.Fatalf("round trip = %#v, %v; want %#v", got, err, want)
		}
		path, _ := AppearancePath()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var document map[string]string
		if err := json.Unmarshal(data, &document); err != nil || len(document) != 1 || document["theme"] != theme {
			t.Fatalf("unexpected JSON document %s: %v", data, err)
		}
		entries, err := os.ReadDir(filepath.Dir(path))
		if err != nil || len(entries) != 1 || entries[0].Name() != "appearance.json" {
			t.Fatalf("temporary files left behind: %v, %v", entries, err)
		}
	}
}

func TestLoadAppearanceMalformed(t *testing.T) {
	appearanceTestHome(t)
	path, _ := AppearancePath()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	for _, data := range []string{"", "{", `{"theme":123}`, `{"theme":"nord"} trailing`} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		got, err := LoadAppearance()
		if err == nil || got != (Appearance{}) || !strings.Contains(err.Error(), path) {
			t.Errorf("malformed %q = %#v, %v", data, got, err)
		}
	}
}

func TestAppearanceReadFailure(t *testing.T) {
	appearanceTestHome(t)
	path, _ := AppearancePath()
	if err := os.MkdirAll(path, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadAppearance(); err == nil {
		t.Fatal("reading directory as appearance file unexpectedly succeeded")
	}
}

func TestSaveAppearanceWriteFailure(t *testing.T) {
	home := appearanceTestHome(t)
	blocked := filepath.Join(home, "blocked")
	if err := os.WriteFile(blocked, []byte("not a directory"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", blocked)
	if err := SaveAppearance(Appearance{Theme: "nord"}); err == nil {
		t.Fatal("save with blocked parent unexpectedly succeeded")
	}
	data, err := os.ReadFile(blocked)
	if err != nil || string(data) != "not a directory" {
		t.Fatal("failed save changed existing file")
	}
}

func TestSaveAppearanceRenameFailureCleansTemp(t *testing.T) {
	appearanceTestHome(t)
	path, _ := AppearancePath()
	if err := os.MkdirAll(path, 0700); err != nil {
		t.Fatal(err)
	}
	if err := SaveAppearance(Appearance{Theme: "nord"}); err == nil {
		t.Fatal("rename over directory unexpectedly succeeded")
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 1 || entries[0].Name() != "appearance.json" || !entries[0].IsDir() {
		t.Fatalf("failed rename changed destination or leaked temporary files: %v, %v", entries, err)
	}
}

func TestSaveAppearancePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permissions")
	}
	appearanceTestHome(t)
	path, _ := AppearancePath()
	// Also tighten an existing public directory/file when replacing them.
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"theme":"old"}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if err := SaveAppearance(Appearance{Theme: "nord"}); err != nil {
		t.Fatal(err)
	}
	for path, mode := range map[string]os.FileMode{filepath.Dir(path): 0700, path: 0600} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != mode {
			t.Errorf("%s mode = %o, want %o", path, got, mode)
		}
	}
}

func TestAppearanceMissingHome(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows home uses USERPROFILE rather than HOME")
	}
	appearanceTestHome(t)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "")
	if _, err := AppearancePath(); err == nil {
		t.Error("missing home unexpectedly resolved")
	}
	if _, err := LoadAppearance(); err == nil {
		t.Error("load without home unexpectedly succeeded")
	}
	if err := SaveAppearance(Appearance{}); err == nil {
		t.Error("save without home unexpectedly succeeded")
	}
}
