package chesstools

import "github.com/mikeb26/chesstools/internal/lichess"

const LichessApiBaseUrl = lichess.CrosstableURL

type CrossTableGames = lichess.CrossTableGames

func GetCrossTable(player1, player2 string) (int, error) {
	return lichess.GetCrossTable(player1, player2, UserAgent)
}
