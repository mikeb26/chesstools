package lichess_test

import (
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/corentings/chess/v2"
	"github.com/mikeb26/chesstools"
	"github.com/mikeb26/chesstools/internal/lichess"
)

func TestConcurrentExplorerReplies(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	http.DefaultTransport = roundTrip(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("{}"))}, nil
	})

	var group sync.WaitGroup
	for _, move := range []string{"e4", "d4", "c4", "Nf3"} {
		game := chesstools.NewOpeningGame().WithMove(move)
		group.Go(func() { game.WithTopReplies(true) })
	}
	group.Wait()
}

func TestExplorerWithoutConfiguredToken(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv(chesstools.LichessTokenEnv, "legacy-test-token")
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	http.DefaultTransport = roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Authorization") != "" {
			t.Error("sent credentials without a configured token")
		}
		return &http.Response{StatusCode: http.StatusUnauthorized, Status: "401 Unauthorized", Body: http.NoBody}, nil
	})
	explorer := lichess.Explorer[chesstools.OpeningResp]{}
	if _, err := explorer.Replies(chess.StartingPosition()); err == nil || !strings.Contains(err.Error(), "ct config") {
		t.Fatalf("expected a setup hint for an unauthorized request, got %v", err)
	}
}
