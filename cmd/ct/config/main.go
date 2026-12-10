package config

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	ctconfig "github.com/mikeb26/chesstools/internal/config"
	"golang.org/x/term"
)

const createTokenURL = "https://lichess.org/account/oauth/token/create?scopes[]=study:read&scopes[]=study:write&scopes[]=team:read&description=chesstools"

func Main(args []string) {
	if err := run(args, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "config:", err)
		os.Exit(1)
	}
}

func run(args []string, in io.Reader, out io.Writer) error {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(out, "usage: ct config")
		fmt.Fprintln(out, "Create the evaluation cache directory and configure a Lichess API access token.")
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
	fmt.Fprintln(out, "Create a Lichess API access token at")
	fmt.Fprintln(out, createTokenURL)
	fmt.Fprint(out, "Lichess API access token (press Enter to skip): ")
	token, err := readToken(in)
	fmt.Fprintln(out)
	if err != nil {
		return fmt.Errorf("read Lichess API token: %w", err)
	}
	if token == "" {
		return nil
	}
	if err := ctconfig.SaveLichessToken(token); err != nil {
		return fmt.Errorf("save Lichess API token: %w", err)
	}
	fmt.Fprintln(out, "Lichess API token saved.")
	return nil
}

func readToken(in io.Reader) (string, error) {
	if file, ok := in.(*os.File); ok && term.IsTerminal(int(file.Fd())) {
		token, err := term.ReadPassword(int(file.Fd()))
		return strings.TrimSpace(string(token)), err
	}
	scanner := bufio.NewScanner(in)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text()), scanner.Err()
}
