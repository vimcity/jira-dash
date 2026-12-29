package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDotEnvExplicitFileSkipsDirectorySearch(t *testing.T) {
	root := t.TempDir()
	cwd := filepath.Join(root, "app")
	if err := os.Mkdir(cwd, 0o700); err != nil {
		t.Fatal(err)
	}
	writeEnv(t, filepath.Join(root, ".env"), "JIRA_ENV_TEST_SOURCE=parent\n")
	writeEnv(t, filepath.Join(cwd, ".env"), "JIRA_ENV_TEST_SOURCE=current\n")
	path := filepath.Join(root, "selected.env")
	writeEnv(t, path, "JIRA_ENV_TEST_SOURCE=selected\n")
	t.Chdir(cwd)
	t.Setenv("JIRA_TUI_ENV_FILE", path)
	t.Setenv("JIRA_ENV_TEST_SOURCE", "")
	LoadDotEnv()
	if got := os.Getenv("JIRA_ENV_TEST_SOURCE"); got != "selected" {
		t.Fatalf("source = %q, want selected", got)
	}
}

func TestLoadDotEnvDirectoryAndProcessPrecedence(t *testing.T) {
	root := t.TempDir()
	cwd := filepath.Join(root, "app")
	if err := os.Mkdir(cwd, 0o700); err != nil {
		t.Fatal(err)
	}
	writeEnv(t, filepath.Join(root, ".env"), "JIRA_ENV_TEST_SOURCE=parent\nJIRA_ENV_TEST_PARENT=parent\nJIRA_ENV_TEST_EXISTING=parent\n")
	writeEnv(t, filepath.Join(cwd, ".env"), "JIRA_ENV_TEST_SOURCE=current\nJIRA_ENV_TEST_EXISTING=current\n")
	t.Chdir(cwd)
	t.Setenv("JIRA_TUI_ENV_FILE", "")
	t.Setenv("JIRA_ENV_TEST_SOURCE", "")
	t.Setenv("JIRA_ENV_TEST_PARENT", "")
	t.Setenv("JIRA_ENV_TEST_EXISTING", "process")
	LoadDotEnv()
	for key, want := range map[string]string{
		"JIRA_ENV_TEST_SOURCE":   "current",
		"JIRA_ENV_TEST_PARENT":   "parent",
		"JIRA_ENV_TEST_EXISTING": "process",
	} {
		if got := os.Getenv(key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
}

func TestLoadDotEnvMissingExplicitFileDoesNotFallBack(t *testing.T) {
	cwd := t.TempDir()
	writeEnv(t, filepath.Join(cwd, ".env"), "JIRA_ENV_TEST_SOURCE=current\n")
	t.Chdir(cwd)
	t.Setenv("JIRA_TUI_ENV_FILE", filepath.Join(cwd, "missing.env"))
	t.Setenv("JIRA_ENV_TEST_SOURCE", "")
	LoadDotEnv()
	if got := os.Getenv("JIRA_ENV_TEST_SOURCE"); got != "" {
		t.Fatalf("source = %q, want unset", got)
	}
}

func writeEnv(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}
