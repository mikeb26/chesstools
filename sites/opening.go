// Package sites selects the opening data used by an existing chesstools game.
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

// Use configures game and returns the selected site. An empty site selects
// Lichess for a username and Chess.com for a member URL. Color is the
// opponent's color. A failed lookup leaves the game's source intact.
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
		game.WithSource(nil).WithOpponent(opponent, color).WithFullRatingRange(opponent != "")
		return Lichess, nil
	case ChessCom:
		archive, err := chesscom.OpenArchive(ctx, opponent, color)
		if err != nil {
			return "", err
		}
		game.WithSource(archive)
		return ChessCom, nil
	default:
		return "", fmt.Errorf("unknown repertoire site %q (use %s or %s)", site, Lichess, ChessCom)
	}
}
