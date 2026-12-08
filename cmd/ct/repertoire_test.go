package main

import (
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mikeb26/chesstools/cmd/ct/repmk"
	"github.com/mikeb26/chesstools/cmd/ct/repvld"
)

type repertoireTransport func(*http.Request) (*http.Response, error)

func (f repertoireTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func mockRepertoireAPIs(t *testing.T, population func(*http.Request) string) {
	t.Helper()
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	http.DefaultTransport = repertoireTransport(func(r *http.Request) (*http.Response, error) {
		var body string
		switch r.URL.Host + r.URL.Path {
		case "api.chess.com/pub/player/tester/games/archives":
			body = `{"archives":["https://api.chess.com/pub/player/tester/games/2025/01"]}`
		case "api.chess.com/pub/player/tester/games/2025/01":
			body = `{"games":[
				{"rules":"chess","white":{"username":"Tester"},"black":{"username":"Other"},"pgn":"[Result \"1-0\"]\n\n1. e4 e5 2. Nf3 1-0"},
				{"rules":"chess","white":{"username":"Other"},"black":{"username":"Tester"},"pgn":"[Result \"0-1\"]\n\n1. d4 f5 2. c4 0-1"}
			]}`
		case "explorer.lichess.ovh/lichess":
			if population == nil {
				t.Fatalf("unexpected population lookup: %s", r.URL)
			}
			body = population(r)
		default:
			t.Fatalf("unexpected request: %s", r.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
}

func TestRepmkOffersLichessMovesAgainstChessComOpponent(t *testing.T) {
	if _, err := exec.LookPath("stockfish"); err != nil {
		t.Skip("stockfish is required for repertoire evaluations")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	lookups := 0
	mockRepertoireAPIs(t, func(r *http.Request) string {
		lookups++
		if !strings.HasPrefix(r.URL.Query().Get("fen"), "rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b ") {
			t.Fatalf("expected a population lookup after 1.e4: %s", r.URL)
		}
		return `{"white":100,"moves":[{"san":"c6","white":100}]}`
	})
	choices, err := os.CreateTemp(t.TempDir(), "choices")
	if err != nil {
		t.Fatal(err)
	}
	defer choices.Close()
	if _, err := choices.WriteString("1\n1\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := choices.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	original := os.Stdin
	os.Stdin = choices
	defer func() { os.Stdin = original }()

	for _, start := range []string{"", "1. e4"} {
		out := filepath.Join(t.TempDir(), "book.pgn")
		repmk.Main([]string{"--color", "black", "--opponent", "www.chess.com/member/tester",
			"--start", start, "--threshold", "0.06", "--nocloudcache", "--output", out})
		data, err := os.ReadFile(out)
		if err != nil || !strings.Contains(string(data), "1. e4 c6") {
			t.Fatalf("start %q: wanted the first Lichess choice in the PGN, got %s (%v)", start, data, err)
		}
	}
	if lookups != 2 {
		t.Errorf("got %d population lookups, want one per build", lookups)
	}
}

func TestRepvldFollowsOnlyOpponentReplies(t *testing.T) {
	for _, tc := range []struct{ color, moves, gap string }{
		{"black", "1. d4 f5", "1. e4"},
		{"black", "1. e4 c6", ""},
		{"white", "1. d4", "1. d4 f5"},
		{"white", "1. d4 f5 2. c4", ""},
	} {
		t.Run(tc.color+"/"+tc.moves, func(t *testing.T) {
			mockRepertoireAPIs(t, nil)
			pgn := filepath.Join(t.TempDir(), "book.pgn")
			if err := os.WriteFile(pgn, []byte("[Result \"*\"]\n\n"+tc.moves+" *\n"), 0600); err != nil {
				t.Fatal(err)
			}
			output, err := os.CreateTemp(t.TempDir(), "report")
			if err != nil {
				t.Fatal(err)
			}
			defer output.Close()
			original := os.Stdout
			os.Stdout = output
			defer func() { os.Stdout = original }()
			repvld.Main([]string{"--site", "chess.com", "--opponent", "tester", "--gapthreshold", "0.06", "--color", tc.color, pgn})
			data, err := os.ReadFile(output.Name())
			if err != nil {
				t.Fatal(err)
			}
			report := string(data)
			if !strings.Contains(report, "Loaded 1 games") || strings.Contains(report, "gap:") != (tc.gap != "") ||
				(tc.gap != "" && !strings.Contains(report, "gap:"+tc.gap)) {
				t.Errorf("expected gap %q, got:\n%s", tc.gap, report)
			}
		})
	}
}
