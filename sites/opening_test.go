package sites_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/corentings/chess/v2"
	"github.com/mikeb26/chesstools"
	"github.com/mikeb26/chesstools/sites"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestDefaultAndExplicitLichess(t *testing.T) {
	t.Setenv("LICHESS_TOKEN", "test-token")
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	var paths []string
	http.DefaultTransport = transport(func(r *http.Request) (*http.Response, error) {
		paths = append(paths, r.URL.Path)
		q := r.URL.Query()
		if r.URL.Host != "explorer.lichess.ovh" || q.Get("fen") == "" || r.Header.Get("Authorization") != "Bearer test-token" {
			t.Fatalf("unexpected explorer request to %s", r.URL)
		}
		if r.URL.Path == "/player" && (q.Get("player") != "tester" || q.Get("color") != "white" || !strings.Contains(q.Get("ratings"), "400,")) {
			t.Fatalf("unexpected player filters in %s", r.URL)
		}
		body := "{\"white\": 1}\n{\"white\": 2, \"recentGames\": [{\"id\": \"test\"}]}\n"
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	for _, site := range []string{"", sites.Lichess} {
		g := chesstools.NewOpeningGame()
		selected, err := sites.Use(t.Context(), g, site, "tester", chess.White)
		if err != nil || selected != sites.Lichess {
			t.Fatalf("selected %q, error %v", selected, err)
		}
		resp := g.WithTopReplies(true).OpeningResp
		if resp.Total() != 2 || len(resp.TopGames) != 1 || resp.TopGames[0].Id != "test" {
			t.Fatalf("unexpected explorer response: %+v", resp)
		}
		chesstools.NewOpeningGame().WithParent(g).WithMove("e4").WithTopReplies(true)
	}
	chesstools.NewOpeningGame().WithTopReplies(true)
	if got := strings.Join(paths, ","); got != "/player,/lichess,/player,/lichess,/lichess" {
		t.Fatalf("unexpected explorer routes: %s", got)
	}
}

func TestInvalidSiteOrOpponent(t *testing.T) {
	for _, pair := range [][2]string{{"other", "player"}, {sites.ChessCom, ""}, {sites.Lichess, "chess.com/member/player"}, {"", "https://other.example/member/player"}} {
		if _, err := sites.Use(t.Context(), chesstools.NewOpeningGame(), pair[0], pair[1], chess.White); err == nil {
			t.Errorf("accepted site %q and opponent %q", pair[0], pair[1])
		}
	}
}
