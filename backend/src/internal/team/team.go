package team

type Team struct {
	Tid      int64   `json:"tid"`
	IsBoy    bool    `json:"is_boy"`
	Name     string  `json:"name"`
	MinAge   int     `json:"min_age"`
	MaxAge   int     `json:"max_age"`
	AvgScore float64 `json:"avg_score"`
}
