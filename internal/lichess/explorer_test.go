package lichess_test

import (
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/mikeb26/chesstools"
)

func TestConcurrentExplorerReplies(t *testing.T) {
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
