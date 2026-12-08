/* Utility for finding players on lichess or chess.com with specific criteria
 * such as having a game with a specific FEN or belonging to a club
 */

package splunk

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/corentings/chess/v2"
	"github.com/mikeb26/chesstools/internal/chesscom"
)

type SplunkOpts struct {
	site         string
	fenColorList string
	playerList   []string
	opponent     string
	club         string
}

const (
	MaxGames = 100
	/* https://lichess.org/api#tag/Opening-Explorer/operation/openingExplorerMaster
	 * states recentGames is limited to 4
	 */
	MinGames       = 4
	LichessBaseUrl = "https://lichess.org"
	LichessSite    = "lichess.org"
	ChessComSite   = "chess.com"
	splunkWorkers  = 16
)

var ErrTooManyGames = errors.New("too many games from this position")
var ErrNoGames = errors.New("no games from this position")

func encodeKey(fen string, color string) string {
	return fmt.Sprintf("%s:%s", fen, color)
}

func decodeKey(key string) (string, chess.Color) {
	parts := strings.Split(key, ":")

	var c chess.Color
	if strings.ToLower(parts[1]) == "white" {
		c = chess.White
	} else {
		c = chess.Black
	}

	return parts[0], c
}

func parseArgs(args []string, opts *SplunkOpts) error {
	f := flag.NewFlagSet("ctsplunk", flag.ContinueOnError)

	var playerList string
	var playerListFile string
	f.StringVar(&opts.site, "site", "", "site to search: lichess.org or chess.com")
	f.StringVar(&opts.fenColorList, "fencolorlist", "", "<fen1:color1>[,<fen2:color2>...]")
	f.StringVar(&playerList, "playerlist", "", "<player1>[,<player2>...]")
	f.StringVar(&playerListFile, "playerlist-file", "", "path to a file containing one player per line")
	f.StringVar(&opts.opponent, "opponent", "", "<player1>")
	f.StringVar(&opts.club, "club", "", "club/team slug or URL")

	err := f.Parse(args)
	if err != nil {
		return err
	}
	if f.NArg() > 0 {
		return fmt.Errorf("unexpected positional argument %q; specify the club with --club <club-slug>", f.Arg(0))
	}
	if opts.site != LichessSite && opts.site != ChessComSite {
		return fmt.Errorf("--site must be either %q or %q", LichessSite, ChessComSite)
	}

	var fenColorListSet, playerListSet, playerListFileSet, opponentSet, clubSet bool
	f.Visit(func(fl *flag.Flag) {
		switch fl.Name {
		case "fencolorlist":
			fenColorListSet = true
		case "playerlist":
			playerListSet = true
		case "playerlist-file":
			playerListFileSet = true
		case "opponent":
			opponentSet = true
		case "club":
			clubSet = true
		}
	})
	if playerListSet && playerListFileSet {
		return fmt.Errorf("--playerlist and --playerlist-file are mutually exclusive")
	}
	if playerListSet {
		if playerList == "" {
			return fmt.Errorf("--playerlist cannot be empty")
		}
		players, err := splitPlayerList(playerList)
		if err != nil {
			return err
		}
		opts.playerList = players
	} else if playerListFileSet {
		if playerListFile == "" {
			return fmt.Errorf("--playerlist-file cannot be empty")
		}
		players, err := readPlayerList(playerListFile)
		if err != nil {
			return fmt.Errorf("read player list: %w", err)
		}
		opts.playerList = players
	} else {
		opts.playerList = []string{}
	}
	if len(opts.playerList) == 0 && (playerListSet || playerListFileSet) {
		return fmt.Errorf("player list contains no players")
	}

	switch opts.site {
	case LichessSite:
		if clubSet && strings.TrimSpace(opts.club) == "" {
			return fmt.Errorf("--club cannot be empty")
		}
		if opts.fenColorList == "" && len(opts.playerList) == 0 && !clubSet {
			return fmt.Errorf("must specify at least 1 of --fencolorlist, --playerlist, --playerlist-file, or --club")
		}
	case ChessComSite:
		if fenColorListSet {
			return fmt.Errorf("--fencolorlist is only supported with --site %s", LichessSite)
		}
		if opponentSet {
			return fmt.Errorf("--opponent is only supported with --site %s", LichessSite)
		}
		if opts.club == "" {
			return fmt.Errorf("--club is required with --site %s", ChessComSite)
		}
		if len(opts.playerList) == 0 {
			return fmt.Errorf("--playerlist or --playerlist-file is required with --site %s", ChessComSite)
		}
		for _, player := range opts.playerList {
			if err := chesscom.ValidateUsername(player); err != nil {
				return err
			}
		}
	}

	return nil
}

func Main(args []string) {
	var opts SplunkOpts
	err := parseArgs(args, &opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ctsplunk: %v\n", err)
		os.Exit(1)
		return
	}

	_, err = mainWork(&opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ctsplunk: %v\n", err)
		os.Exit(1)
		return
	}
}

func mainWork(opts *SplunkOpts) ([]string, error) {
	switch opts.site {
	case LichessSite:
		return lichessMainWork(opts)
	case ChessComSite:
		return chessComMainWork(opts)
	default:
		return nil, fmt.Errorf("unsupported site %q", opts.site)
	}
}
