package repvld

import (
	"errors"
	"os"
	"os/exec"
	"testing"

	"github.com/corentings/chess/v2"
	"github.com/mikeb26/chesstools/internal/config"
)

func TestNewRepValidator(t *testing.T) {
	opts := RepValidatorOpts{
		color:           chess.White,
		gapThreshold:    0.04,
		minMoveNum2Eval: 3,
	}
	rv := NewRepValidator(&opts, []string{"foo.pgn", "bar.pgn"})
	if rv.opts.color != chess.White {
		t.Fatalf("NewRepValidator failed to initialize color")
	}
	if rv.pgnFileList == nil || len(rv.pgnFileList) != 2 {
		t.Fatalf("NewRepValidator failed to initialize pgn file list")
	}
	if rv.moveMap == nil || len(rv.moveMap) != 0 {
		t.Fatalf("NewRepValidator failed to initialize moveMap")
	}
	if rv.gameList == nil || len(rv.gameList) != 0 {
		t.Fatalf("NewRepValidator failed to initialize gameList")
	}
	if rv.whiteConflictList == nil || len(rv.whiteConflictList) != 0 {
		t.Fatalf("NewRepValidator failed to initialize w conflict list")
	}
	if rv.blackConflictList == nil || len(rv.blackConflictList) != 0 {
		t.Fatalf("NewRepValidator failed to initialize w conflict list")
	}
}

func TestLoad(t *testing.T) {
	if _, err := exec.LookPath("stockfish"); err != nil {
		t.Skip("skipping repvld integration test: stockfish is not available")
	}
	if token, err := config.LichessToken(); err != nil {
		t.Fatal(err)
	} else if token == "" {
		t.Skip("skipping repvld integration test: no Lichess API token configured")
	}

	opts := RepValidatorOpts{
		color:           chess.White,
		gapThreshold:    0.04,
		minMoveNum2Eval: 3,
	}
	rv := NewRepValidator(&opts, []string{"../../../assets/test1.pgn"})
	err := rv.Load()
	if err != nil {
		t.Fatalf("rv.Load() failed: %v", err)
	}

	if rv.uniquePosCount != 47 {
		t.Fatalf("Expected 47 uniquePosCount but got %v", rv.uniquePosCount)
	}
	if rv.dupPosCount != 61 {
		t.Fatalf("Expected 61 dupPosCount but got %v", rv.dupPosCount)
	}
	if rv.conflictPosCount != 13 {
		t.Fatalf("Expected 13 conflictPosCount but got %v", rv.conflictPosCount)
	}
	if len(rv.whiteConflictList) != 3 {
		t.Fatalf("Expected 3 whiteConflicts but got %v", len(rv.whiteConflictList))
	}
	if len(rv.blackConflictList) != 10 {
		t.Fatalf("Expected 10 blackConflicts but got %v", len(rv.blackConflictList))
	}
	if rv.whiteConflictList[0].existingMove.move != "Qe2" ||
		rv.whiteConflictList[0].conflictMove.move != "Bf4" {
		t.Fatalf("1st conflict does not match")
	}
	if rv.whiteConflictList[1].existingMove.move != "f4" ||
		rv.whiteConflictList[1].conflictMove.move != "Bd3" {
		t.Fatalf("2nd conflict does not match existing:%v conflict:%v",
			rv.whiteConflictList[1].existingMove.move,
			rv.whiteConflictList[1].conflictMove.move)
	}
	if rv.whiteConflictList[2].existingMove.move != "O-O" ||
		rv.whiteConflictList[2].conflictMove.move != "e5" {
		t.Fatalf("3rd conflict does not match existing:%v conflict:%v",
			rv.whiteConflictList[2].existingMove.move,
			rv.whiteConflictList[2].conflictMove.move)
	}
}

func TestMissingFileLoad(t *testing.T) {
	opts := RepValidatorOpts{
		color:           chess.Black,
		gapThreshold:    0.04,
		minMoveNum2Eval: 3,
	}
	rv := NewRepValidator(&opts, []string{"bogus.pgn"})
	err := rv.Load()
	if err == nil {
		t.Fatalf("rv.Load() succeeded but should have failed")
	}
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("rv.Load() failed as expected but not with correct error value: %v", err)
	}
}

func TestCorruptFileLoad(t *testing.T) {
	opts := RepValidatorOpts{
		color:           chess.Black,
		gapThreshold:    0.04,
		minMoveNum2Eval: 3,
	}
	rv := NewRepValidator(&opts, []string{"../../../assets/test2.pgn"})
	err := rv.Load()
	if err == nil {
		t.Fatalf("rv.Load() succeeded but should have failed")
	}
	if errors.Is(err, os.ErrNotExist) {
		t.Fatalf("rv.Load() failed as expected but not with correct error value: %v", err)
	}
}
