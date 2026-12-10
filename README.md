# chesstools (`ct`)

[![Release](https://img.shields.io/github/v/release/mikeb26/chesstools)](https://github.com/mikeb26/chesstools/releases)
[![CircleCI](https://img.shields.io/circleci/build/github/mikeb26/chesstools/main?label=CircleCI)](https://app.circleci.com/pipelines/github/mikeb26/chesstools)
[![Go Reference](https://pkg.go.dev/badge/github.com/mikeb26/chesstools.svg)](https://pkg.go.dev/github.com/mikeb26/chesstools)
[![License: MIT](https://img.shields.io/github/license/mikeb26/chesstools)](LICENSE)

`chesstools` is a Go library and a single command-line tool, `ct`, for working with chess PGNs, FENs, openings, repertoires, Lichess data, and Stockfish evaluations.

It is especially useful for players who maintain opening repertoires, analyze recurring positions, or need scriptable PGN/FEN utilities.

## Features

- Convert PGNs to FENs, including move ranges, colors, and PGN variations.
- Render FEN positions as terminal-friendly ASCII boards.
- Generate all legal Chess960 starting FENs.
- Look up ECO codes and opening names from embedded Lichess opening data.
- Evaluate a FEN or PGN position with Stockfish, with local and Lichess cloud cache support.
- Build opening repertoires using Lichess Explorer, with optional opponent preparation from Lichess or Chess.com games.
- Validate repertoires for transpositional consistency, book gaps, and optional engine recommendations.
- Filter PGN files by player or position.
- Search Lichess games to find players who reached specified positions.
- Fetch PGNs directly from Lichess game and study URLs where a command accepts PGN input.

## Installation

### Download the latest Linux release binary

```bash
mkdir -p "$HOME/bin"
curl -L https://github.com/mikeb26/chesstools/releases/latest/download/ct -o "$HOME/bin/ct"
chmod 755 "$HOME/bin/ct"
# Add $HOME/bin to your PATH if it is not already there.
```

### Install with Go

```bash
go install github.com/mikeb26/chesstools/cmd/ct@latest
```

### Install with Brew

```bash
brew install mikeb26/tap/chesstools
```

### Build from source

```bash
git clone https://github.com/mikeb26/chesstools.git
cd chesstools
make
```

## Configuration

Run `ct config` to create the evaluation cache and set up Lichess access. Follow the link in the prompt to create a token, or paste the token you previously used with `LICHESS_TOKEN`. The terminal hides your input. Run `ct config` again to replace the token. Pressing Enter skips token setup and preserves any saved token.

On Linux, the cache defaults to `~/.config/chesstools/cache` and the token is saved in `~/.config/chesstools/.lichess_api_token` with permissions `0400` (owner read-only). Both paths honor `XDG_CONFIG_HOME`.

## Quick start

```sh
# See available commands
ct --help

# Print the final FEN from a PGN
ct pgn2fen game.pgn

# Print every FEN from a PGN read from stdin
cat game.pgn | ct pgn2fen --all

# Render a board
ct fencat "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

# Evaluate a position
ct eval --fen "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1" --depth 12

# Validate a white repertoire PGN
ct repvld --color white repertoire.pgn

# Create a new repertoire interactively
ct repmk --color white --output white-repertoire.pgn
```

Use `ct help <command>` or `ct <command> --help` for command-specific options.

## Agent skill

In this checkout, try asking Codex “Use `$chesstools` to extract every position in `assets/test1.pgn`, including variations.”

To use the skill from other projects, install `ct` on your `PATH` and copy or symlink the `.agents/skills/chesstools` directory into `~/.agents/skills/`. [Skill instructions](.agents/skills/chesstools/SKILL.md)

## Commands

| Command | What it does |
| --- | --- |
| `ct 960gen` | Prints legal Chess960 starting FENs, one per line. |
| `ct config` | Creates the evaluation cache directory and prompts for a Lichess API access token. |
| `ct eval` | Evaluates a FEN, a PGN position, or a file/stdin list of FENs with Stockfish/cache support. |
| `ct fencat` | Renders one or more FENs as ASCII boards. |
| `ct pgn2fen` | Converts PGN games to final positions or selected position ranges. Supports stdin and variation expansion. |
| `ct pgnfilt` | Filters PGNs by normalized FEN or by the White player tag. |
| `ct pgnmk` | Interactively creates PGN files with tags, clocks, results, ECO, and opening names. |
| `ct repmk` | Builds repertoire PGNs using your move choices, an existing PGN, or Stockfish. Can prepare lines against a specific player. |
| `ct repvld` | Checks for conflicting repertoire moves and gaps against all players or a named opponent. Can also score moves with Stockfish. |
| `ct splunk` | Searches Lichess players by FEN/color or Chess.com players by club membership. |
| `ct upgrade` | Upgrades the installed `ct` binary to the latest GitHub release, or uses Homebrew for Homebrew installs. |
| `ct version` | Prints the embedded `ct` version. |

## Examples

### Convert PGNs to FENs

```sh
# Final position of each game
ct pgn2fen games.pgn

# Every position, including PGN variations
ct pgn2fen --all --includevar games.pgn

# Only positions where Black is to move between moves 5 and 12
ct pgn2fen --color black --startmove 5 --endmove 12 games.pgn

# A Lichess game or study URL can be used where a PGN file is expected
ct pgn2fen https://lichess.org/abcdefgh
ct pgn2fen https://lichess.org/study/abcdefgh
```

### Evaluate positions

```sh
# Evaluate one FEN for 30 seconds
ct eval --fen "<fen>" --time 30

# Evaluate one FEN to a fixed depth
ct eval --fen "<fen>" --depth 16

# Evaluate a position from a PGN after White's 12th move
ct eval --pgn game.pgn --move 12 --turn white

# Evaluate a list of FENs from a file or stdin
ct eval --fenfile positions.txt --depth 10
cat positions.txt | ct eval --fenfile - --cacheonly
```

Evaluation results are cached under the user's config directory by default, typically `~/.config/chesstools/cache` on Linux. `ct eval` can also read Lichess cloud evaluations unless `--nocloudcache` is set.

### Search players

`ct splunk` requires a target site: `--site lichess.org` or `--site chess.com`.

```sh
# Search Lichess players who reached a position as White
ct splunk --site lichess.org --fencolorlist "<fen>:white"

# Restrict a Lichess search to named players (inline or one player per line in a file)
ct splunk --site lichess.org --fencolorlist "<fen>:black" --playerlist alice,bob
ct splunk --site lichess.org --fencolorlist "<fen>:black" --playerlist-file players.txt

# Print the players from a list that belong to a Chess.com club
ct splunk --site chess.com --club example-club --playerlist-file players.txt
```

`--playerlist` and `--playerlist-file` are mutually exclusive. `--fencolorlist` and `--opponent` apply only to Lichess. For a private Lichess team's member list, use `--club` and configure a token with the `team:read` scope.

### Work with repertoires

```sh
# Validate that a repertoire always chooses the same move in transposed positions
ct repvld --color white white-repertoire.pgn

# Validate and ask Stockfish to flag moves that differ from its best move
ct repvld --color black --depth 14 black-repertoire.pgn

# Build a repertoire from Lichess Explorer data, starting after a move sequence
ct repmk --color white --start "1. e4 c5 2. Nf3" --output sicilian-repertoire.pgn

# Build in consolidated format, preserving an existing repertoire
ct repmk --color black --input black-current.pgn --output black-next.pgn --format consolidated
```

### Prepare for an opponent

```sh
ct repmk --color black --site chess.com --opponent foo --threshold 0.06 --output black-prep.pgn
ct repvld --color black --site chess.com --opponent foo --gapthreshold 0.06 black-prep.pgn
```

Here foo's Chess.com games as White determine which White moves to cover. After `1.e4`, the menu for Black shows moves from the Lichess population explorer with its usual rating and speed filters. If foo has never played a reply after your chosen move, that branch ends. The 6% cutoff applies to the cumulative probability of the opponent's moves along a line. Gap checking follows your PGN for Black's moves.

Both commands accept a bare username on `lichess.org` by default. Use `--site chess.com` for a Chess.com username, or pass a member URL such as `--opponent www.chess.com/member/foo`. Omitting the opponent uses the Lichess population for both colors. Each Chess.com run indexes the player's moves in completed standard games from the normal starting position, combining positions reached through different move orders.

## External dependencies and API access

Some commands work fully offline, but analysis and Lichess-backed workflows need extra setup:

- **Stockfish** must be installed as `stockfish` on `PATH` for `ct eval`, repertoire building (including cached evaluations), and Stockfish-backed validation.
- **Lichess APIs** provide opening explorer, team membership, cloud evaluation, crosstable, game export, and study export data. Opening Explorer and private team lookups use the token saved by `ct config`.
- Lichess rate limits are respected by waiting and retrying after HTTP 429 responses.

## Library usage

The root module can also be imported by Go programs:

```go
package main

import (
    "fmt"

    "github.com/mikeb26/chesstools"
)

func main() {
    normalized, err := chesstools.NormalizeFEN("rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 7 23")
    if err != nil {
        panic(err)
    }

    fmt.Println(normalized)
    fmt.Println(len(chesstools.Get960StartFENs()))
}
```

See the [Go package documentation](https://pkg.go.dev/github.com/mikeb26/chesstools) for exported APIs.

Configure an opponent on an existing opening game with `github.com/mikeb26/chesstools/sites`. The color argument is the opponent's color.

```go
game := chesstools.NewOpeningGame()
if _, err := sites.Use(ctx, game, sites.ChessCom, "foo", chess.White); err != nil {
    return err
}
whiteReplies := game.WithTopReplies(true).OpeningResp
afterE4 := chesstools.NewOpeningGame().WithParent(game).WithMove("e4")
blackChoices := afterE4.WithTopReplies(true).OpeningResp
```

Both roles use the `chesstools.OpeningSource` interface. Library callers can supply population statistics with `WithSource` and a player's statistics with `WithOpponentSource(source, color)`. Child positions inherit both.

## Development

```sh
# Run all tests. Some integration tests require Stockfish or a configured Lichess token.
go test ./...

# Run a narrower set of fast/package tests
go test ./cmd/ct/pgn2fen ./cmd/ct/eval ./cmd/ct/repvld

# Build the CLI
go build ./cmd/ct
```

The `Makefile` can also build a local `./ct` binary. It manages vendoring for build targets, while direct `go test`/`go build` commands work in module mode.

Project layout:

```text
.
├── *.go                 # root chesstools library package
├── cmd/ct               # ct CLI entrypoint and subcommands
├── eco                  # ECO/opening TSV data embedded by openings.go
├── assets               # PGN fixtures
└── cmd/ct/*/tests       # command-specific test fixtures
```

## Contributing

Issues and pull requests are welcome. For code changes:

1. Keep changes focused and preserve existing CLI output/flag behavior unless the change is intentional.
2. Run `gofmt` on modified Go files.
3. Run the narrowest relevant tests first, then broader tests when your environment has the needed dependencies.
4. Do not commit local caches, secrets, large PGN databases, Stockfish binaries, or generated vendor artifacts unless explicitly required.

## License

`chesstools` is released under the [MIT License](LICENSE).
