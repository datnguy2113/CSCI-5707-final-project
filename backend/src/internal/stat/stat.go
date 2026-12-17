package stat

type Stat struct {
	GameId int64 `json:"gameId"`
	Tid    int64 `json:"teamId"`
	Score  int   `json:"score"`
}

type AvgScoreByTeam struct {
	Tid      int64   `json:"tid"`
	AvgScore float64 `json:"avg_score"`
	IsBoy    bool    `json:"is_boy"`
	Name     string  `json:"name"`
}

type AvgScoreByDivision struct {
	DivId    int64   `json:"divid"`
	AvgScore float64 `json:"avg_score"`
	MinAge   int64   `json:"min_age"`
	MaxAge   int64   `json:"max_age"`
}

type Score struct {
	Tid   int64  `json:"tid"`
	Score int64  `json:"score"`
	Name  string `json:"name"`
}

type TeamsNumByMonth struct {
	Month    int `json:"month"`
	TeamsNum int `json:"teams_num"`
}
