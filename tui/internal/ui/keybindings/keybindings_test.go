package keybindings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadUsesExplicitFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "keys.json")
	if err := os.WriteFile(path, []byte(`{"copy_title":"y","copy_description":"Y"}`), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("JIRA_TUI_KEYBINDINGS_FILE", path)
	loaded := Load()
	if loaded.CopyTitle != "y" || loaded.CopyDesc != "Y" {
		t.Fatalf("unexpected bindings: %+v", loaded)
	}
}
