package chesstools

import (
	_ "embed"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/corentings/chess/v2"
	"github.com/mikeb26/chesstools/internal/lichess"
)

const (
	LichessDbBaseUrl = lichess.ExplorerURL
	PlayerDbBaseUrl  = lichess.PlayerExplorerURL

	// LichessTokenEnv names the environment variable used by earlier releases.
	//
	// Deprecated: Use "ct config" to set the Lichess API token.
	LichessTokenEnv = "LICHESS_TOKEN"
)

//go:embed eco/all_fen.tsv
var openingNamesTsvText string

type Opening struct {
	eco  string
	name string
}

var openingsByFEN map[string]*Opening
var openingsByNormalFEN map[string]*Opening

type OpeningGame struct {
	G           *chess.Game
	Parent      *OpeningGame
	openingName string
	Eco         string
	OpeningResp *OpeningResp
	Threshold   float64 // percent of games

	eval            bool
	fullRatingRange bool
	allSpeeds       bool
	fromFen         bool
	opponent        string
	opponentColor   chess.Color
	haveTopReplies  bool

	populationSource OpeningSource
	opponentSource   OpeningSource
}

func (openingGame *OpeningGame) String() string {
	return openingGame.openingName
}

func (openingGame *OpeningGame) Turn() chess.Color {
	return openingGame.G.Position().Turn()
}

func NewOpeningGame() *OpeningGame {
	g := chess.NewGame()

	openingGame := &OpeningGame{
		G:               g,
		Parent:          nil,
		openingName:     "",
		Eco:             "",
		OpeningResp:     &OpeningResp{},
		Threshold:       0.9999999999,
		eval:            false,
		fullRatingRange: false,
		allSpeeds:       false,
		fromFen:         false,
		opponent:        "",
		opponentColor:   chess.NoColor,
		haveTopReplies:  false,
	}

	return openingGame
}

func (openingGame *OpeningGame) WithThreshold(threshold float64) *OpeningGame {
	openingGame.Threshold = threshold

	return openingGame
}

// WithOpponent uses the Lichess player's replies when colorIn is to move.
func (openingGame *OpeningGame) WithOpponent(playerIn string, colorIn chess.Color) *OpeningGame {
	openingGame.WithOpponentSource(nil, colorIn)
	openingGame.opponent = playerIn

	return openingGame
}

func (openingGame *OpeningGame) WithAllSpeeds(fetchAllSpeeds bool) *OpeningGame {
	openingGame.allSpeeds = fetchAllSpeeds

	return openingGame
}

func (openingGame *OpeningGame) WithFullRatingRange(fetchFullRatingRange bool) *OpeningGame {
	openingGame.fullRatingRange = fetchFullRatingRange

	return openingGame
}

func (openingGame *OpeningGame) WithFEN(fen string) *OpeningGame {
	newGameArgs, err := chess.FEN(fen)
	if err != nil {
		log.Fatalf("FEN invalid err:%v fen:%v", err, fen)
	}

	openingGame = openingGame.WithGame(chess.NewGame(newGameArgs))
	openingGame.fromFen = true

	return openingGame
}

func (openingGame *OpeningGame) WithParent(parent *OpeningGame) *OpeningGame {
	openingGame.G = parent.G.Clone()
	openingGame.fromFen = parent.fromFen
	openingGame.opponent = parent.opponent
	openingGame.opponentColor = parent.opponentColor
	openingGame.populationSource = parent.populationSource
	openingGame.opponentSource = parent.opponentSource
	openingGame.Parent = parent

	return openingGame.withECO()
}

func (openingGame *OpeningGame) WithGame(game *chess.Game) *OpeningGame {
	openingGame.G = game

	if openingGame.Parent != nil {
		log.Fatal("WithGame() and WithParent() are mutually exclusive")
	}

	return openingGame.withECO()
}

func (openingGame *OpeningGame) WithMove(move string) *OpeningGame {
	if move != "" {
		startMlen := len(openingGame.G.Moves())
		startPlen := len(openingGame.G.Positions())

		err := openingGame.G.PushNotationMove(move, chess.UCINotation{}, nil)
		if err != nil {
			err = openingGame.G.PushNotationMove(move,
				chess.AlgebraicNotation{}, nil)
		}
		if err != nil {
			if move == "Kh1" { // hack for 960 encoded castle
				move = "O-O"
				err = openingGame.G.PushNotationMove(move,
					chess.AlgebraicNotation{}, nil)
			}
		}
		if err != nil {
			log.Fatalf("Could not parse move:%v in %v", move,
				openingGame.G.Moves())
		}
		// sanity check for https://github.com/CorentinGS/chess/pull/63
		if len(openingGame.G.Moves()) != startMlen+1 {
			log.Fatalf("WARN: len(moves) unchanged after pushing:%v in game:%v",
				move, openingGame.G.String())
		}
		if len(openingGame.G.Positions()) != startPlen+1 {
			log.Fatalf("WARN len(positions) unchanged after pushing:%v in game:%v",
				move, openingGame.G.String())
		}
	}

	return openingGame.withECO()
}

func (g *OpeningGame) replySource() OpeningSource {
	source := g.populationSource
	var opponent string
	if g.Turn() == g.opponentColor && (g.opponent != "" || g.opponentSource != nil) {
		source = g.opponentSource
		opponent = g.opponent
	}
	if source != nil {
		return source
	}
	return lichess.Explorer[OpeningResp]{
		UserAgent: UserAgent, Opponent: opponent,
		FullRatingRange: g.fullRatingRange, AllSpeeds: g.allSpeeds,
	}
}

func (openingGame *OpeningGame) WithTopReplies(fetchTop bool) *OpeningGame {
	if !fetchTop {
		return openingGame
	}
	var err error
	openingGame.OpeningResp, err = openingGame.replySource().Replies(openingGame.G.Position())
	if err != nil {
		log.Fatalf("Could not fetch top moves err:'%v' fen:'%v' g:'%v'",
			err, openingGame.G.Position().XFENString(), openingGame.String())
	}
	resp := openingGame.OpeningResp
	if len(resp.TopGames) == 0 {
		resp.TopGames = resp.RecentGames
		resp.RecentGames = make([]GameInfo, 0)
	}
	openingGame.haveTopReplies = true

	return openingGame
}

func (openingGame *OpeningGame) withECO() *OpeningGame {
	var ok bool

	fen := openingGame.G.Position().XFENString()
	opening, ok := openingsByFEN[fen]
	if !ok {
		fen, err := NormalizeFEN(fen)
		if err == nil {
			opening, ok = openingsByNormalFEN[fen]
		}
	}
	if !ok {
		if openingGame.Parent != nil {
			openingGame.openingName = openingGame.Parent.openingName
			openingGame.Eco = openingGame.Parent.Eco
		} else {
			openingGame.openingName = ""
			openingGame.Eco = ""
		}
	} else {
		openingGame.openingName = opening.name
		openingGame.Eco = opening.eco
	}

	return openingGame
}

func (openingGame *OpeningGame) WithEval(doEval bool, noCloudCache bool) *OpeningGame {
	openingGame.eval = doEval
	if doEval {
		err := openingGame.getEvalsForResp(noCloudCache)
		if err != nil {
			log.Fatalf("Could not fetch evals err:%v in %v", err,
				openingGame.String())
		}
	}

	return openingGame
}

func (openingGame *OpeningGame) ChoicesString(ignoreThreshold bool) string {
	var sb strings.Builder

	total := openingGame.OpeningResp.Total()

	for idx, mv := range openingGame.OpeningResp.Moves {
		tmpGame := NewOpeningGame().WithParent(openingGame).WithMove(mv.San).WithThreshold(openingGame.Threshold)
		gameName := tmpGame.String()

		mvTotal := mv.Total()
		if !ignoreThreshold && Pct(mvTotal, total) < openingGame.Threshold {
			continue
		}
		sb.WriteString(fmt.Sprintf("  %v. %v (%v) [%v]\n", idx+1, mv.San,
			PctS(mvTotal, total), gameName))
		sb.WriteString(fmt.Sprintf("      Winning Percentages: ["))
		sb.WriteString(fmt.Sprintf("White:%v ", PctS(mv.WhiteWins, mvTotal)))
		sb.WriteString(fmt.Sprintf("Black:%v ", PctS(mv.BlackWins, mvTotal)))
		sb.WriteString(fmt.Sprintf("Draws:%v]\n", PctS(mv.Draws, mvTotal)))

		if openingGame.eval && mv.Eval != nil {
			sb.WriteString(fmt.Sprintf("      Eval: "))
			if mv.Eval.Mate != 0 {
				sb.WriteString(fmt.Sprintf("Mate:%v [", mv.Eval.Mate))
			} else {
				sb.WriteString(fmt.Sprintf("%v [", mv.Eval.CP))
			}
			if mv.Eval.WinPct != 0.0 || mv.Eval.DrawPct != 0.0 ||
				mv.Eval.LossPct != 0.0 {
				sb.WriteString(fmt.Sprintf("wdl:%v%%/%v%%/%v%% ",
					uint(mv.Eval.WinPct*100), uint(mv.Eval.DrawPct*100),
					uint(mv.Eval.LossPct*100)))
			}
			if mv.Eval.SearchTimeInSeconds != 0.0 {
				sb.WriteString(fmt.Sprintf("time:%vs ",
					uint(mv.Eval.SearchTimeInSeconds)))
			} else if mv.Eval.Depth != 0 {
				sb.WriteString(fmt.Sprintf("depth:%v ", mv.Eval.Depth))
			}
			sb.WriteString(fmt.Sprintf("type:%v]\n", mv.Eval.Type))
		}
	}

	return sb.String()
}

// ReplyProbability returns the cumulative probability of a reply and whether
// it meets this opening's threshold. Only opponent moves contribute a factor.
func (openingGame *OpeningGame) ReplyProbability(parentPct float64, move MoveStats) (float64, bool) {
	total := openingGame.OpeningResp.Total()
	if total == 0 {
		return 0, false
	}
	pct := parentPct * Pct(move.Total(), total)
	cutoff := openingGame.Threshold
	// Products such as (41/50)*(3/41) can round just below an exact 6% cutoff.
	if pct < cutoff && cutoff-pct <= cutoff*1e-14 {
		pct = cutoff
	}
	return pct, pct >= cutoff
}

func Pct(numerator int, denominator int) float64 {
	pctFloat := float64(numerator) / float64(denominator)
	return pctFloat
}

func PctS(numerator int, denominator int) string {
	pctInt := int(Pct(numerator, denominator) * 100.0)
	return fmt.Sprintf("%v%%", pctInt)
}

func PctS2(pctf float64) string {
	pctInt := int(pctf * 100.0)
	return fmt.Sprintf("%v%%", pctInt)
}

func init() {
	openingsByFEN = make(map[string]*Opening)
	openingsByNormalFEN = make(map[string]*Opening)
	for _, openingRow := range strings.Split(openingNamesTsvText, "\n") {
		openingFields := strings.Split(openingRow, ";")
		if len(openingFields) != 3 {
			continue
		}

		fen := openingFields[0]
		ecoIn := openingFields[1]
		nameIn := openingFields[2]
		openingsByFEN[fen] = &Opening{
			eco:  ecoIn,
			name: nameIn,
		}
		normalizedFen, err := NormalizeFEN(fen)
		if err == nil {
			openingsByNormalFEN[normalizedFen] = &Opening{
				eco:  ecoIn,
				name: nameIn,
			}
		}
	}
}

func (openingGame *OpeningGame) getEvalsForResp(noCloudCache bool) error {
	if !openingGame.haveTopReplies {
		return fmt.Errorf("bug: caller must call WithTopReplies() prior to WithEval()")
	}
	evalCtx := NewEvalCtx(true)
	if noCloudCache {
		evalCtx = evalCtx.WithoutCloudCache()
	}
	defer evalCtx.Close()
	evalCtx.InitEngine()

	for idx, mv := range openingGame.OpeningResp.Moves {
		tmpGame := NewOpeningGame().WithParent(openingGame).WithMove(mv.San).WithThreshold(openingGame.Threshold)
		evalCtx.SetFEN(tmpGame.G.FEN())
		openingGame.OpeningResp.Moves[idx].Eval = evalCtx.Eval()
	}

	return nil
}

func getMoveCountFromFEN(fen string) int {
	// move count is encoded as the last token in the fen
	fenTokens := strings.Split(fen, " ")
	lastTokenIdx := len(fenTokens) - 1

	ret, _ := strconv.ParseInt(fenTokens[lastTokenIdx], 10, 32)
	return int(ret)
}

func (openingGame *OpeningGame) GetMoveCount() int {
	return getMoveCountFromFEN(openingGame.G.Position().XFENString())
}

func GetOpeningName(fen string) string {
	opening, ok := openingsByFEN[fen]
	if !ok {
		fen, err := NormalizeFEN(fen)
		if err == nil {
			opening, ok = openingsByNormalFEN[fen]
		}
	}
	if !ok {
		return ""
	}

	return opening.name
}

func GetOpeningEco(fen string) string {
	opening, ok := openingsByFEN[fen]
	if !ok {
		fen, err := NormalizeFEN(fen)
		if err == nil {
			opening, ok = openingsByNormalFEN[fen]
		}
	}
	if !ok {
		return ""
	}

	return opening.eco
}
