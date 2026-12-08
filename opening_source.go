package chesstools

import "github.com/corentings/chess/v2"

// OpeningSource supplies opening statistics for a position. Each response's
// moves belong to the caller, which may annotate them with evaluations.
type OpeningSource interface {
	Replies(*chess.Position) (*OpeningResp, error)
}

// WithSource uses source for this game and its children. A nil source selects
// the default explorer configured by WithOpponent, WithAllSpeeds and WithFullRatingRange.
func (g *OpeningGame) WithSource(source OpeningSource) *OpeningGame {
	g.source = source
	return g
}
