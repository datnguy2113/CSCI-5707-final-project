package game

import "time"

type Game struct {
	GameId     int64     `json:"gameId"`
	Field      int       `json:"field"`
	Referee    string    `json:"referee"`
	Date       time.Time `json:"date"`
	Divid      int64     `json:"divid"`
	Tourid     int64     `json:"tourid"`
	HomeTeamId int64     `json:"home_team_id"`
	AwayTeamId int64     `json:"away_team_id"`
}

type GameStat struct {
	GameId   int64
	TeamdId  int64
	Date     time.Time
	TeamName string
	Score    int
	Field    int
	Referee  string
	IsHome   bool
}

type GameRecord struct {
	GameId        int64  `json:"gameId"`
	Day           int    `json:"day"`
	Month         int    `json:"month"`
	Year          int    `json:"year"`
	HomeTeamId    int64  `json:"home_team_id"`
	HomeTeamName  string `json:"home_team_name"`
	HomeTeamScore int    `json:"home_team_score"`
	AwayTeamId    int64  `json:"away_team_id"`
	AwayTeamName  string `json:"away_team_name"`
	AwayTeamScore int    `json:"away_team_score"`
	Field         *int   `json:"field"`
	Referee       string `json:"referee"`
}
