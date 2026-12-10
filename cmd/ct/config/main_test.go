package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigSetsUpCache(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	var out strings.Builder
	if err := run(nil, &out); err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(home, ".config", "chesstools", "cache")
	entry := filepath.Join(cache, "existing")
	if err := os.WriteFile(entry, []byte("cached evaluation"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run(nil, &out); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(entry); err != nil || string(data) != "cached evaluation" {
		t.Fatalf("existing cache entry = %q, error %v", data, err)
	}
}

func TestConfigHelp(t *testing.T) {
	base := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", base)
	var out strings.Builder
	if err := run([]string{"--help"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "usage: ct config") {
		t.Fatalf("unexpected help: %q", out.String())
	}
	if _, err := os.Stat(filepath.Join(base, "chesstools")); !os.IsNotExist(err) {
		t.Fatalf("stat after --help: %v", err)
	}
}
