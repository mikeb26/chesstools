package chesstools

import "github.com/corentings/chess/v2"

// OpeningSource supplies opening statistics for a position. Each response's
// moves belong to the caller, which may annotate them with evaluations.
type OpeningSource interface {
	Replies(*chess.Position) (*OpeningResp, error)
}

// WithSource sets the source for everyone's replies in this game and its children.
// A nil source uses Lichess Explorer.
func (g *OpeningGame) WithSource(source OpeningSource) *OpeningGame {
	g.populationSource = source
	return g
}

// WithOpponentSource uses source when color is to move, including in child
// positions. A nil source clears the opponent selection.
func (g *OpeningGame) WithOpponentSource(source OpeningSource, color chess.Color) *OpeningGame {
	g.opponent = ""
	g.opponentColor = color
	g.opponentSource = source
	return g
}
