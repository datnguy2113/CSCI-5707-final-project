package stat

type AvgScoresByTeamResponse struct {
	AvgScores []AvgScoreByTeam `json:"avg_scores"`
}

type Rank struct {
	Tid      int64   `json:"tid"`
	TeamName string  `json:"team_name"`
	IsBoy    bool    `json:"is_boy"`
	Wins     int     `json:"wins"`
	Losses   int     `json:"losses"`
	WinRate  float64 `json:"win_rate"`
}

type AvgScoreByDivisionResponse struct {
	AvgScores []AvgScoreByDivision `json:"avg_scores"`
}

type ScoresResponse struct {
	Scores []Score `json:"scores"`
}

type Standing struct {
	Wins   int64 `json:"wins"`
	Losses int64 `json:"losses"`
}
