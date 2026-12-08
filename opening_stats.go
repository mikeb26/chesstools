package chesstools

type MoveStats struct {
	Uci       string `json:"uci"`
	San       string `json:"san"`
	WhiteWins int    `json:"white"`
	BlackWins int    `json:"black"`
	Draws     int    `json:"draws"`

	Eval *EvalResult //only valid when getEval==true
}

type PlayerInfo struct {
	Name   string `json:"name"`
	Rating int    `json:"rating"`
}

type GameInfo struct {
	Uci    string     `json:"uci"`
	Id     string     `json:"id"`
	Winner string     `json:"winner"`
	Speed  string     `json:"speed"`
	Mode   string     `json:"mode"`
	Year   int        `json:"year"`
	Month  string     `json:"month"`
	Black  PlayerInfo `json:"black"`
	White  PlayerInfo `json:"white"`
}

type OpeningResp struct {
	WhiteWins   int         `json:"white"`
	BlackWins   int         `json:"black"`
	Draws       int         `json:"draws"`
	Moves       []MoveStats `json:"moves"`
	TopGames    []GameInfo  `json:"topGames"`
	RecentGames []GameInfo  `json:"recentGames"`
}

func (openingResp *OpeningResp) Total() int {
	return openingResp.BlackWins + openingResp.WhiteWins + openingResp.Draws
}

func (mv *MoveStats) Total() int {
	return mv.BlackWins + mv.WhiteWins + mv.Draws
}
