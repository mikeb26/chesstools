---
name: chesstools
description: Use the chesstools CLI (ct) or Go library for PGN and FEN processing, Chess960 starts, Stockfish evaluations, opening lookups, repertoire building and validation, and player searches by position or club.
---

# chesstools

Use `ct` on `PATH`, or run `go run ./cmd/ct` in its place from the chesstools repository root. For a standalone Go install, use `go install github.com/mikeb26/chesstools/cmd/ct@latest`. [Installation options](https://github.com/mikeb26/chesstools#installation)

Use `ct --help` to find commands and `ct help <command>` for flags. Put flags before positional filenames and quote each FEN as one argument.

| Task | Command |
| --- | --- |
| Set up the evaluation cache and Lichess API token | `ct config` |
| Get the final FEN of each game | `ct pgn2fen games.pgn` |
| Extract every position, including variations | `ct pgn2fen --all --includevar games.pgn` |
| Find games that reached a position on the main line | `ct pgnfilt --fen "$fen" games.pgn` |
| Draw the board for a position | `ct fencat "$fen"` |
| List all 960 Chess960 starting positions as FENs | `ct 960gen` |
| Evaluate a position to depth 16 | `ct eval --fen "$fen" --depth 16` |
| Check a White repertoire for conflicting moves after transpositions | `ct repvld --color white repertoire.pgn` |
| Extend an existing Black repertoire | `ct repmk --color black --input black.pgn --output black-next.pgn` |
| Prepare against a Chess.com player's White moves | `ct repmk --site chess.com --opponent foo --color black --threshold 0.06 --output black-prep.pgn` |
| Check gaps against that player's moves | `ct repvld --site chess.com --opponent foo --color black --gapthreshold 0.06 black-prep.pgn` |

- Give `pgn2fen` a filename or a Lichess game or study URL for multiple games or variation expansion. Omit the filename to read a single game's main line from stdin.
- `ct eval` requires `stockfish` on `PATH`, including for cache-only reads. To evaluate a batch, pipe one FEN per line into `ct eval --fenfile - --depth 16`. Add `--nocloudcache` to skip Lichess cloud evaluation lookups.
- For opponent preparation, a bare username defaults to Lichess. Use `--site chess.com` or a Chess.com member URL in `--opponent` to use that player's archived replies. At your turn, `repmk` offers moves from the Lichess population explorer, which may require an API token configured with `ct config`. Repertoire output uses Stockfish for cached evaluations. Supply a fresh `--output` when extending a PGN.
- Generation and gap checking use cumulative opponent-move probabilities. Use the same cutoff in `--threshold` and `--gapthreshold` to check the generated lines. Gap checking follows your PGN on your turns. Read the conflict count for your repertoire color.
- Find players who reached a position as White with `ct splunk --site lichess.org --fencolorlist "${fen}:white"`. For Chess.com club membership, pass `--site chess.com`, `--club`, and `--playerlist-file` to `ct splunk`.

For Go code, import `github.com/mikeb26/chesstools`. Use `NormalizeFEN` to compare positions across move orders while ignoring the move counters. Use `GetOpeningName` and `GetOpeningEco` to look up a FEN in the embedded opening data. [Go package reference](https://pkg.go.dev/github.com/mikeb26/chesstools)
