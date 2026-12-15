package stat

type Stat struct {
	GameId int64 `json:"gameId"`
	Tid int64 `json:"teamId"`
	Score int `json:"score"`
}


type AvgScore struct {
	Tid int64 `json:"tid"`
	AvgScore float64 `json:"avg_score"`
	Name string `json:"name"`
}

type Score struct {
	Tid int64 `json:"tid"`
	Score int64 `json:"score"`
	Name string `json:"name"`
}

