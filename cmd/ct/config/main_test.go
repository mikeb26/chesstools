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
	if err := run(nil, strings.NewReader("\n"), &out); err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(home, ".config", "chesstools", "cache")
	if _, err := os.Stat(filepath.Join(filepath.Dir(cache), ".lichess_api_token")); !os.IsNotExist(err) {
		t.Fatalf("token file after skipping setup: %v", err)
	}
	entry := filepath.Join(cache, "existing")
	if err := os.WriteFile(entry, []byte("cached evaluation"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run(nil, strings.NewReader(""), &out); err != nil {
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
	if err := run([]string{"--help"}, nil, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "usage: ct config") {
		t.Fatalf("unexpected help: %q", out.String())
	}
	if _, err := os.Stat(filepath.Join(base, "chesstools")); !os.IsNotExist(err) {
		t.Fatalf("stat after --help: %v", err)
	}
}

func TestConfigSavesAndReplacesToken(t *testing.T) {
	base := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", base)
	path := filepath.Join(base, "chesstools", ".lichess_api_token")
	for _, tc := range []struct{ input, want string }{
		{" first-test-token \r\n", "first-test-token"},
		{"\n", "first-test-token"},
		{"second-test-token", "second-test-token"},
	} {
		var out strings.Builder
		if err := run(nil, strings.NewReader(tc.input), &out); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), createTokenURL) || strings.Contains(out.String(), tc.want) {
			t.Fatal("expected the token creation link and hidden token input")
		}
		if data, err := os.ReadFile(path); err != nil || string(data) != tc.want {
			t.Fatalf("unexpected saved token, read error %v", err)
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != 0o400 {
			t.Fatalf("token permissions = %04o, want 0400", got)
		}
	}
}
