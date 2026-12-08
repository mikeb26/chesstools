package lichess_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/corentings/chess/v2"
	"github.com/mikeb26/chesstools"
	"github.com/mikeb26/chesstools/internal/lichess"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestPGNExportsCrosstableAndCloud(t *testing.T) {
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	const pgn = "1. e4 *"
	fen := chess.StartingPosition().XFENString()
	cloudCalls := 0
	http.DefaultTransport = roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "lichess.org" || r.Method != http.MethodGet {
			t.Fatalf("unexpected request to %s", r.URL)
		}
		var body string
		switch r.URL.Path {
		case "/game/export/abcdefgh":
			if r.URL.Query().Get("evals") != "0" || r.URL.Query().Get("clocks") != "0" {
				t.Errorf("unexpected export options: %s", r.URL)
			}
			body = pgn
		case "/study/abcdefgh.pgn":
			body = pgn
		case "/api/crosstable/alice/bob":
			body = "{\"nbGames\":5}"
		case "/api/cloud-eval":
			if r.URL.Query().Get("fen") != fen || r.URL.Query().Get("multiPv") != "1" || r.URL.Query().Get("variant") != "standard" {
				t.Errorf("unexpected cloud options: %s", r.URL)
			}
			cloudCalls++
			body = "{\"depth\":18,\"pvs\":[{\"moves\":\"e2e4\",\"cp\":25}]}"
			if cloudCalls == 2 {
				body = "{\"error\":\"Not found\"}"
			}
		default:
			t.Fatalf("unexpected request to %s", r.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})

	for _, address := range []string{"https://lichess.org/abcdefghWXYZ", "https://lichess.org/study/abcdefgh"} {
		r, err := chesstools.OpenPgn(address)
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(r)
		r.Close()
		if err != nil || string(data) != pgn {
			t.Fatalf("%s returned %q, %v", address, data, err)
		}
	}
	if n, err := chesstools.GetCrossTable("alice", "bob"); err != nil || n != 5 {
		t.Fatalf("crosstable returned %d, %v", n, err)
	}
	result, err := lichess.CloudEval(fen, chesstools.UserAgent)
	if err != nil || result == nil || result.Depth != 18 {
		t.Fatalf("cloud evaluation returned %+v, %v", result, err)
	}
	if cp, mate, best := lichess.MainLine(result, chess.StartingPosition()); cp != 25 || mate != 0 || best != "e4" {
		t.Fatalf("unexpected main line: %d, %d, %s", cp, mate, best)
	}
	if result, err := lichess.CloudEval(fen, chesstools.UserAgent); err != nil || result != nil {
		t.Fatalf("missing evaluation returned %+v, %v", result, err)
	}
}
