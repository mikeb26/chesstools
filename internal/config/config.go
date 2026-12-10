package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

const lichessTokenFile = ".lichess_api_token"

func CacheDir() (string, error) {
	return path("cache")
}

func path(name string) (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "chesstools", name), nil
}

// LichessToken returns an empty string when no token has been configured.
func LichessToken() (string, error) {
	name, err := path(lichessTokenFile)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(name)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

func SaveLichessToken(token string) error {
	name, err := path(lichessTokenFile)
	if err != nil {
		return err
	}
	dir := filepath.Dir(name)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	// Replace the read-only token only after its successor is ready.
	file, err := os.CreateTemp(dir, lichessTokenFile+"-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if _, err = file.WriteString(token); err == nil {
		err = file.Chmod(0o400)
	}
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), name)
}
