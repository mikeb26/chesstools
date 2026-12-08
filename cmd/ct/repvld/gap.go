package repvld

import (
	"context"
	"fmt"

	"github.com/corentings/chess/v2"
	"github.com/mikeb26/chesstools"
	"github.com/mikeb26/chesstools/sites"
)

type gapVisit struct {
	fen  string
	skip int
}

func (rv *RepValidator) buildRep(openingGame *chesstools.OpeningGame, totalPct float64, gapSkip int, path map[gapVisit]bool) error {
	if method := openingGame.G.Method(); method == chess.Checkmate || method == chess.Stalemate {
		return nil
	}
	if openingGame.Turn() == rv.opts.color {
		fen, err := chesstools.NormalizeFEN(openingGame.G.Position().XFENString())
		if err != nil {
			return err
		}
		mv := rv.moveMap[fen].move
		if mv == "" {
			if gapSkip == 0 && openingGame.Parent != nil {
				fmt.Printf("  gap:%v(%v) pct:%v\n", openingGame.G.String(),
					openingGame.String(), chesstools.PctS2(totalPct))
			}
			return nil
		}
		// Repetitions can otherwise follow an archived line indefinitely.
		visit := gapVisit{fen, gapSkip}
		if path[visit] {
			return nil
		}
		path[visit] = true
		defer delete(path, visit)
		childGame := chesstools.NewOpeningGame().WithParent(openingGame).WithMove(mv).WithThreshold(openingGame.Threshold)
		return rv.buildRep(childGame, totalPct, gapSkip, path)
	} // else

	openingGame.WithTopReplies(true)
	for _, mv := range openingGame.OpeningResp.Moves {
		childTotalPct, include := openingGame.ReplyProbability(totalPct, mv)
		if !include {
			continue
		}

		childGame := chesstools.NewOpeningGame().WithParent(openingGame).WithMove(mv.San).WithThreshold(openingGame.Threshold)
		childGapSkip := gapSkip
		if childGapSkip > 0 {
			childGapSkip--
			childTotalPct = totalPct
		}
		if err := rv.buildRep(childGame, childTotalPct, childGapSkip, path); err != nil {
			return err
		}
	}
	return nil
}

func (rv *RepValidator) checkForGaps() error {
	openingGame := chesstools.NewOpeningGame().WithThreshold(rv.opts.gapThreshold)
	if _, err := sites.Use(context.Background(), openingGame, rv.opts.site, rv.opts.opponent, rv.opts.color.Other()); err != nil {
		return err
	}

	return rv.buildRep(openingGame, 1.0, rv.opts.gapSkip, make(map[gapVisit]bool))
}
