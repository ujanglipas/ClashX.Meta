package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadConfig(t *testing.T) {
	t.Run("reads non-empty config", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "config.yaml")
		want := []byte("port: 7890\n")
		if err := os.WriteFile(path, want, 0600); err != nil {
			t.Fatal(err)
		}

		got, err := readConfig(path)
		if err != nil {
			t.Fatalf("readConfig() error = %v", err)
		}
		if string(got) != string(want) {
			t.Fatalf("readConfig() = %q, want %q", got, want)
		}
	})

	t.Run("rejects empty config", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "config.yaml")
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}

		got, err := readConfig(path)
		if err == nil || !strings.Contains(err.Error(), "is empty") {
			t.Fatalf("readConfig() error = %v, want empty-config error", err)
		}
		if got != nil {
			t.Fatalf("readConfig() = %q, want nil for empty config", got)
		}
	})

	t.Run("reports missing config", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "missing.yaml")

		got, err := readConfig(path)
		if !os.IsNotExist(err) {
			t.Fatalf("readConfig() error = %v, want not-exist error", err)
		}
		if got != nil {
			t.Fatalf("readConfig() = %q, want nil for missing config", got)
		}
	})
}
