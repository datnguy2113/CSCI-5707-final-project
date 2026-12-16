package stat

type AvgScoresResponse struct {
	AvgScores []AvgScore `json:"avg_scores"`
}

type AvgScoreByDivisionResponse struct {
	AvgScores []AvgScoreByDivision `json:"avg_scores"`
}

type ScoresResponse struct {
	Scores []Score `json:"scores"`
}

type Standing struct {
	Wins int64 `json:"wins"`
	Losses int64 `json:"losses"`
}