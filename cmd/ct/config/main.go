package config

import (
	"errors"
	"fmt"
	"io"
	"os"

	ctconfig "github.com/mikeb26/chesstools/internal/config"
)

func Main(args []string) {
	if err := run(args, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "config:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(out, "usage: ct config")
		fmt.Fprintln(out, "Create the evaluation cache directory.")
		return nil
	}
	if len(args) != 0 {
		return errors.New("does not accept arguments")
	}

	dir, err := ctconfig.CacheDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	fmt.Fprintln(out, "Cache directory:", dir)
	return nil
}
