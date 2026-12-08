package chesscom

import (
	"strings"
	"testing"

	"github.com/corentings/chess/v2"
	"github.com/mikeb26/chesstools"
)

func TestChessComPositionCounts(t *testing.T) {
	book := make(archiveBook)
	start := chess.StartingPosition().XFENString()
	for _, pgn := range []string{
		"[Result \"1-0\"]\n\n1. Nf3 d5 2. d4 Nf6 3. c4 e6 1-0",
		"[Result \"1/2-1/2\"]\n\n1. d4 d5 2. Nf3 Nf6 3. g3 {[%clk 0:02:34]} 1/2-1/2",
		"[Result \"0-1\"]\n\n1. Nf3 Nf6 2. Ng1 Ng8 3. e4 d5 0-1",
		"[Result \"0-1\"]\n\n0-1",
		"[Result \"*\"]\n\n1. a4 *",
		"[FEN \"8/8/8/8/8/1k6/7P/6K1 w - - 0 1\"]\n[Result \"1-0\"]\n\n1. h4 1-0",
	} {
		game, err := chess.NewScanner(strings.NewReader(pgn)).ParseNext()
		if err != nil {
			t.Fatal(err)
		}
		if err := book.addGame(game, start, chess.White); err != nil {
			t.Fatal(err)
		}
	}
	opening := chesstools.NewOpeningGame().WithSource(book)
	root := opening.WithTopReplies(true).OpeningResp
	if root.Total() != 3 || root.WhiteWins != 1 || root.Draws != 1 || root.BlackWins != 1 ||
		len(root.Moves) != 2 || root.Moves[0].San != "Nf3" || root.Moves[0].Total() != 2 {
		t.Fatalf("unexpected starting position counts: %+v", root)
	}
	black := chesstools.NewOpeningGame().WithParent(opening).WithMove("Nf3").WithTopReplies(true)
	if black.OpeningResp.Total() != 0 {
		t.Fatalf("White's archive included Black's replies: %+v", black.OpeningResp)
	}
	for _, line := range []string{"Nf3 d5 d4 Nf6", "d4 d5 Nf3 Nf6"} {
		node := opening
		for _, move := range strings.Fields(line) {
			node = chesstools.NewOpeningGame().WithParent(node).WithMove(move)
		}
		replies := node.WithTopReplies(true).OpeningResp
		if replies.Total() != 2 || len(replies.Moves) != 2 ||
			replies.Moves[0] != (chesstools.MoveStats{San: "c4", Uci: "c2c4", WhiteWins: 1}) ||
			replies.Moves[1] != (chesstools.MoveStats{San: "g3", Uci: "g2g3", Draws: 1}) {
			t.Fatalf("%s: unexpected transposition counts: %+v", line, replies)
		}
		// Analysis of one move order must not alter the book for the other.
		replies.Moves[0].Eval = &chesstools.EvalResult{}
	}
}

func TestArchiveUsername(t *testing.T) {
	for _, name := range []string{"Tester", "www.chess.com/member/Tester/", "https://chess.com/member/Tester"} {
		if got, err := archiveUsername(name); err != nil || got != "tester" {
			t.Errorf("%q: got %q, %v", name, got, err)
		}
	}
	for _, name := range []string{"", "two names", "https://other.example/member/player", "chess.com/club/name", "chess.com/member/"} {
		if _, err := archiveUsername(name); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
}
