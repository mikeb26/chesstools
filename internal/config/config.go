package config

import (
	"os"
	"path/filepath"
)

func CacheDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "chesstools", "cache"), nil
}
