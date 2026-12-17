package game

import "time"

type CreateGameRequest struct {
	Field      int       `json:"field"`
	Referee    string    `json:"referee"`
	Date       time.Time `json:"date"`
	Divid      int64     `json:"divid"`
	Tourid     int64     `json:"tourid"`
	HomeTeamId int64     `json:"home_team_id"`
	AwayTeamId int64     `json:"away_team_id"`
}

type CreateGameResponse struct {
	GameId int64 `json:"gameId"`
}

type GameRecordsResponse struct {
	GameRecords []GameRecord `json:"game_records"`
}
