package chesscom

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/corentings/chess/v2"
	"github.com/mikeb26/chesstools"
)

const Site = "chess.com"

func archiveUsername(opponent string) (string, error) {
	name := strings.TrimSpace(opponent)
	if strings.Contains(name, "/") {
		raw := name
		if !strings.Contains(raw, "://") {
			raw = "https://" + raw
		}
		u, err := url.Parse(raw)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil ||
			(!strings.EqualFold(u.Host, Site) && !strings.EqualFold(u.Host, "www."+Site)) {
			return "", fmt.Errorf("expected a Chess.com member URL")
		}
		var ok bool
		name, ok = strings.CutPrefix(strings.TrimSuffix(u.Path, "/"), "/member/")
		if !ok || strings.Contains(name, "/") {
			return "", fmt.Errorf("expected a Chess.com profile at /member/<username>")
		}
	}
	if name == "" {
		return "", fmt.Errorf("Chess.com requires an opponent username or member URL")
	}
	if err := ValidateUsername(name); err != nil {
		return "", err
	}
	return strings.ToLower(name), nil
}

type archiveBook map[string][]chesstools.MoveStats

type archivedGame struct {
	URL          string
	PGN          string
	Rules        string
	InitialSetup string `json:"initial_setup"`
	White, Black struct{ Username string }
}

// OpenArchive indexes the opponent's moves as color in completed standard games.
func OpenArchive(ctx context.Context, opponent string, color chess.Color) (chesstools.OpeningSource, error) {
	username, err := archiveUsername(opponent)
	if err != nil {
		return nil, err
	}
	if color != chess.White && color != chess.Black {
		return nil, fmt.Errorf("opponent color must be white or black")
	}
	client := &http.Client{Timeout: 30 * time.Second}
	endpoint := BaseURL + "/player/" + username + "/games/archives"
	var index struct{ Archives []string }
	if err := GetJSON(ctx, client, endpoint, chesstools.UserAgent, &index); err != nil {
		return nil, fmt.Errorf("load Chess.com archives for %s: %w", username, err)
	}
	if index.Archives == nil {
		return nil, fmt.Errorf("missing archives in Chess.com response for %s", username)
	}

	book := make(archiveBook)
	seenGames := make(map[string]bool)
	start := chess.StartingPosition().XFENString()
	for _, month := range index.Archives {
		if !strings.HasPrefix(month, BaseURL+"/player/") {
			return nil, fmt.Errorf("unexpected Chess.com archive URL %q", month)
		}
		var archive struct{ Games []archivedGame }
		if err := GetJSON(ctx, client, month, chesstools.UserAgent, &archive); err != nil {
			return nil, fmt.Errorf("load %s: %w", month, err)
		}
		if archive.Games == nil {
			return nil, fmt.Errorf("missing games in Chess.com archive %s", month)
		}
		for _, entry := range archive.Games {
			player := entry.White.Username
			if color == chess.Black {
				player = entry.Black.Username
			}
			if !strings.EqualFold(player, username) || entry.Rules != "chess" || entry.PGN == "" ||
				(entry.InitialSetup != "" && entry.InitialSetup != start) || seenGames[entry.URL] {
				continue
			}
			if entry.URL != "" {
				seenGames[entry.URL] = true
			}
			game, err := chess.NewScanner(strings.NewReader(entry.PGN)).ParseNext()
			if err != nil {
				return nil, fmt.Errorf("parse Chess.com game %s in %s: %w", entry.URL, month, err)
			}
			if err := book.addGame(game, start, color); err != nil {
				return nil, fmt.Errorf("index Chess.com game %s: %w", entry.URL, err)
			}
		}
	}
	if len(book) == 0 {
		return nil, fmt.Errorf("no completed standard games with moves for %s as %s", username, color.Name())
	}
	return book, nil
}

func (book archiveBook) addGame(game *chess.Game, start string, color chess.Color) error {
	// Chess.com records agreed draws in the Result tag even when the
	// movetext parser leaves the outcome undecided.
	outcome := chess.Outcome(game.GetTagPair("Result"))
	if outcome == "" {
		outcome = game.Outcome()
	}
	if outcome != chess.WhiteWon && outcome != chess.BlackWon && outcome != chess.Draw {
		return nil
	}
	positions := game.Positions()
	if positions[0].XFENString() != start {
		return nil
	}
	// One vote per game and position, even if the players repeat moves.
	seen := make(map[string]bool)
	for i, move := range game.Moves() {
		pos := positions[i]
		if pos.Turn() != color {
			continue
		}
		key, err := chesstools.NormalizeFEN(pos.XFENString())
		if err != nil {
			return err
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		uci := chess.UCINotation{}.Encode(pos, move)
		moves := book[key]
		index := slices.IndexFunc(moves, func(m chesstools.MoveStats) bool { return m.Uci == uci })
		if index == -1 {
			index = len(moves)
			moves = append(moves, chesstools.MoveStats{Uci: uci, San: chess.AlgebraicNotation{}.Encode(pos, move)})
			book[key] = moves
		}
		switch outcome {
		case chess.WhiteWon:
			moves[index].WhiteWins++
		case chess.BlackWon:
			moves[index].BlackWins++
		case chess.Draw:
			moves[index].Draws++
		}
	}
	return nil
}

func (book archiveBook) Replies(pos *chess.Position) (*chesstools.OpeningResp, error) {
	key, err := chesstools.NormalizeFEN(pos.XFENString())
	if err != nil {
		return nil, err
	}
	// WithEval annotates the caller's copy of the moves.
	resp := &chesstools.OpeningResp{Moves: slices.Clone(book[key])}
	slices.SortFunc(resp.Moves, func(a, b chesstools.MoveStats) int {
		return cmp.Or(cmp.Compare(b.Total(), a.Total()), strings.Compare(a.San, b.San))
	})
	for _, move := range resp.Moves {
		resp.WhiteWins += move.WhiteWins
		resp.Draws += move.Draws
		resp.BlackWins += move.BlackWins
	}
	return resp, nil
}
