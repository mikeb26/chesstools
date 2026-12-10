package sites_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/corentings/chess/v2"
	"github.com/mikeb26/chesstools"
	"github.com/mikeb26/chesstools/internal/config"
	"github.com/mikeb26/chesstools/sites"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type fixedReplies struct{ draws int }

func (f fixedReplies) Replies(*chess.Position) (*chesstools.OpeningResp, error) {
	return &chesstools.OpeningResp{Draws: f.draws}, nil
}

func TestDefaultAndExplicitLichess(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := config.SaveLichessToken("test-token"); err != nil {
		t.Fatal(err)
	}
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
		if r.URL.Path == "/lichess" && q.Get("ratings") != "2200,2500" {
			t.Fatalf("unexpected population ratings in %s", r.URL)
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

	g := chesstools.NewOpeningGame().WithSource(fixedReplies{draws: 10})
	if _, err := sites.Use(t.Context(), g, sites.Lichess, "tester", chess.White); err != nil {
		t.Fatal(err)
	}
	if got := g.WithTopReplies(true).OpeningResp.Total(); got != 2 {
		t.Fatalf("wanted the player's two games, got %d", got)
	}
	if got := g.WithMove("e4").WithTopReplies(true).OpeningResp.Total(); got != 10 {
		t.Fatalf("wanted the supplied population source's ten games, got %d", got)
	}
}

func TestChessComOpponentAndLichessPopulation(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	const month = "https://api.chess.com/pub/player/tester/games/2025/01"
	const games = `{"games":[
		{"white":{"username":"Tester"},"black":{"username":"Other"},"rules":"chess","pgn":"[Result \"1-0\"]\n\n1. e4 e5 2. Nf3 1-0"},
		{"white":{"username":"Other"},"black":{"username":"Tester"},"rules":"chess","pgn":"[Result \"0-1\"]\n\n1. e4 c5 2. Nf3 0-1"}
	]}`
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	http.DefaultTransport = transport(func(r *http.Request) (*http.Response, error) {
		var body string
		switch {
		case r.URL.String() == "https://api.chess.com/pub/player/tester/games/archives":
			body = `{"archives":["` + month + `"]}`
		case r.URL.String() == month:
			body = games
		case r.URL.Host == "explorer.lichess.ovh" && r.URL.Path == "/lichess":
			query := r.URL.Query()
			if query.Has("player") || query.Has("color") || query.Get("ratings") != "2200,2500" {
				t.Fatalf("unexpected population filters in %s", r.URL)
			}
			if strings.Contains(query.Get("fen"), " w ") {
				body = `{"moves":[{"san":"d4"}]}`
			} else {
				body = `{"moves":[{"san":"c6"}]}`
			}
		default:
			t.Fatalf("unexpected request to %s", r.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})

	check := func(game *chesstools.OpeningGame, want string) {
		t.Helper()
		moves := game.WithTopReplies(true).OpeningResp.Moves
		if want == "" && len(moves) == 0 {
			return
		}
		if len(moves) != 1 || moves[0].San != want {
			t.Fatalf("%s: got %+v, want %q", game.G.Position(), moves, want)
		}
	}
	root := chesstools.NewOpeningGame()
	if _, err := sites.Use(t.Context(), root, "", "www.chess.com/member/Tester", chess.White); err != nil {
		t.Fatal(err)
	}
	check(root, "e4")
	black := chesstools.NewOpeningGame().WithParent(root).WithMove("e4")
	check(black, "c6")
	check(chesstools.NewOpeningGame().WithParent(black).WithMove("c6"), "")

	if _, err := sites.Use(t.Context(), root, sites.ChessCom, "Tester", chess.Black); err != nil {
		t.Fatal(err)
	}
	check(root, "d4")
	black = chesstools.NewOpeningGame().WithParent(root).WithMove("e4")
	check(black, "c5")
	check(chesstools.NewOpeningGame().WithParent(black).WithMove("c5"), "d4")

	if _, err := sites.Use(t.Context(), black, "", "", chess.Black); err != nil {
		t.Fatal(err)
	}
	check(black, "c6")
}

func TestInvalidSiteOrOpponent(t *testing.T) {
	for _, pair := range [][2]string{{"other", "player"}, {sites.ChessCom, ""}, {sites.Lichess, "chess.com/member/player"}, {"", "https://other.example/member/player"}} {
		if _, err := sites.Use(t.Context(), chesstools.NewOpeningGame(), pair[0], pair[1], chess.White); err == nil {
			t.Errorf("accepted site %q and opponent %q", pair[0], pair[1])
		}
	}
}
