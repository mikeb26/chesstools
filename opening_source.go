package chesstools

import "github.com/corentings/chess/v2"

// OpeningSource supplies opening statistics for a position. Each response's
// moves belong to the caller, which may annotate them with evaluations.
type OpeningSource interface {
	Replies(*chess.Position) (*OpeningResp, error)
}
