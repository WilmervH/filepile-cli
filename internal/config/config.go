package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const envVar = "FILEPILE_URL"

type Source string

const (
	SourceFlag    Source = "flag"
	SourceEnv     Source = "env"
	SourceFile    Source = "file"
	SourceMissing Source = "missing"
)

type File struct {
	Server string `json:"server"`
}

// Path returns the resolved config file path, honoring XDG_CONFIG_HOME with a
// fallback to ~/.config/filepile/config.json.
func Path() (string, error) {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "filepile", "config.json"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "filepile", "config.json"), nil
}

func Load() (File, error) {
	p, err := Path()
	if err != nil {
		return File{}, err
	}
	b, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return File{}, nil
		}
		return File{}, err
	}
	var f File
	if err := json.Unmarshal(b, &f); err != nil {
		return File{}, fmt.Errorf("parse %s: %w", p, err)
	}
	f.Server = strings.TrimRight(strings.TrimSpace(f.Server), "/")
	return f, nil
}

func Save(f File) error {
	p, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, b, 0o644)
}

// Resolve picks the server URL using precedence: flag > env > file. Returns
// the value, where it came from, and any error.
func Resolve(flagValue string) (string, Source, error) {
	if v := strings.TrimRight(strings.TrimSpace(flagValue), "/"); v != "" {
		return v, SourceFlag, nil
	}
	if v := strings.TrimRight(strings.TrimSpace(os.Getenv(envVar)), "/"); v != "" {
		return v, SourceEnv, nil
	}
	f, err := Load()
	if err != nil {
		return "", SourceMissing, err
	}
	if f.Server != "" {
		return f.Server, SourceFile, nil
	}
	return "", SourceMissing, nil
}
