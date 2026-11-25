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

func TestSavedViewActionsAreConfigurable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "keys.json")
	data := []byte(`{"save_view":"ctrl+s","rename_view":"R","toggle_pin":"p","delete_view":"ctrl+x","reverse_sort":"ctrl+r"}`)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("JIRA_TUI_KEYBINDINGS_FILE", path)
	loaded := Load()
	if loaded.SaveView != "ctrl+s" || loaded.RenameView != "R" || loaded.TogglePin != "p" || loaded.DeleteView != "ctrl+x" || loaded.ReverseSort != "ctrl+r" {
		t.Fatalf("saved-view bindings not loaded: %+v", loaded)
	}
}
