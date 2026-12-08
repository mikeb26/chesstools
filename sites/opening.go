// Package sites selects the opponent's reply source for a repertoire.
package sites

import (
	"context"
	"fmt"
	"strings"

	"github.com/corentings/chess/v2"
	"github.com/mikeb26/chesstools"
	"github.com/mikeb26/chesstools/internal/chesscom"
	"github.com/mikeb26/chesstools/internal/lichess"
)

const (
	Lichess  = lichess.Site
	ChessCom = chesscom.Site
)

// Use configures the opponent's replies and returns the selected site.
// Everyone's source defaults to Lichess Explorer. An empty site selects
// Lichess for a username and Chess.com for a member URL. Color is the opponent's color.
// A failed lookup leaves the game's sources intact.
func Use(ctx context.Context, game *chesstools.OpeningGame, site, opponent string, color chess.Color) (string, error) {
	site = strings.ToLower(strings.TrimSpace(site))
	opponent = strings.TrimSpace(opponent)
	if strings.Contains(opponent, "/") {
		if site != "" && site != ChessCom {
			return "", fmt.Errorf("opponent profile URL conflicts with site %q", site)
		}
		site = ChessCom
	}
	if opponent != "" && color != chess.White && color != chess.Black {
		return "", fmt.Errorf("opponent color must be white or black")
	}
	switch site {
	case "", Lichess:
		game.WithOpponent(opponent, color)
		return Lichess, nil
	case ChessCom:
		archive, err := chesscom.OpenArchive(ctx, opponent, color)
		if err != nil {
			return "", err
		}
		game.WithOpponentSource(archive, color)
		return ChessCom, nil
	default:
		return "", fmt.Errorf("unknown repertoire site %q (use %s or %s)", site, Lichess, ChessCom)
	}
}
