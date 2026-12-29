package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Appearance stores local presentation preferences, independent of Jira config.
// Theme IDs and runtime overrides are validated by the UI, not this package.
type Appearance struct {
	Theme string `json:"theme"`
}

// AppearancePath follows XDG on every platform, including macOS.
func AppearancePath() (string, error) {
	if configHome := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); configHome != "" {
		return filepath.Join(configHome, "jira-tui", "appearance.json"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("locate appearance config: %w", err)
	}
	return filepath.Join(home, ".config", "jira-tui", "appearance.json"), nil
}

// LoadAppearance returns an empty preference when no appearance file exists.
func LoadAppearance() (Appearance, error) {
	path, err := AppearancePath()
	if err != nil {
		return Appearance{}, err
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return Appearance{}, nil
	}
	if err != nil {
		return Appearance{}, fmt.Errorf("read appearance config %s: %w", path, err)
	}
	var appearance Appearance
	if err := json.Unmarshal(data, &appearance); err != nil {
		return Appearance{}, fmt.Errorf("parse appearance config %s: %w", path, err)
	}
	return appearance, nil
}

// SaveAppearance atomically replaces the preference with a private file.
func SaveAppearance(appearance Appearance) error {
	path, err := AppearancePath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(appearance, "", "  ")
	if err != nil {
		return fmt.Errorf("encode appearance config: %w", err)
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("create appearance directory: %w", err)
	}
	if err := os.Chmod(dir, 0700); err != nil {
		return fmt.Errorf("secure appearance directory: %w", err)
	}
	file, err := os.CreateTemp(dir, ".appearance-*")
	if err != nil {
		return fmt.Errorf("create appearance file: %w", err)
	}
	defer os.Remove(file.Name())
	if _, err := file.Write(append(data, '\n')); err != nil {
		file.Close()
		return fmt.Errorf("write appearance config: %w", err)
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return fmt.Errorf("sync appearance config: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close appearance config: %w", err)
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return fmt.Errorf("replace appearance config: %w", err)
	}
	return nil
}
