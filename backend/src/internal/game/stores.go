package game

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)


type Repository struct {
	db *pgx.Conn
}

func NewRepository(db *pgx.Conn) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) getGameById(id int64) (Game, error) {
	var game Game;
	err := r.db.QueryRow(context.Background(), `
		SELECT *
		FROM Games G
		WHERE G.gameId = ($1)
	`, id).Scan(&game.GameId, &game.Field, &game.Referee, &game.Date, &game.Divid, &game.Tourid, &game.HomeTeamId, &game.AwayTeamId)
	if err != nil {
		fmt.Println("Error in repo layer")
		fmt.Println(err)
	}
	return game, err
}

func (r *Repository) createGame(req CreateGameRequest) (int64, error){
	var id int64;
	err := r.db.QueryRow(context.Background(), `
		INSERT INTO Games (field, referee, date, divid, tourid, home_team_id, away_team_id)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING gameId
	`, req.Field, req.Referee, req.Date, req.Divid, req.Tourid, req.HomeTeamId, req.AwayTeamId).Scan(&id)
	if err != nil {
		fmt.Println("Error in repo layer")
		fmt.Println(err)
	}
	return id, err
}

func (r *Repository) getGameStatsByTeamId(teamId int64) ([]GameStat,error) {
	gameStats := []GameStat{}
	rows, err := r.db.Query(context.Background(),`
		SELECT G.gameid, T.tid, G.date, T.name, S.score, G.field, G.referee, G.home_team_id = T.tid AS is_home
		FROM Games G, Stats S, Teams T
		WHERE (G.home_team_id = ($1) OR 
			  G.away_team_id = ($1)) AND 
			  S.gameid = G.gameid AND  
			  S.tid = T.tid 
	`, teamId)
	if err != nil {
		fmt.Println("Error in repo layer")
		fmt.Println(err)
	}
	for rows.Next() {
		var gameStat GameStat
		err := rows.Scan(&gameStat.GameId,
		&gameStat.TeamdId,
		&gameStat.Date,
		&gameStat.TeamName,
		&gameStat.Score,
		&gameStat.Field,
		&gameStat.Referee,
		&gameStat.IsHome,
		)
		if err != nil {
			fmt.Println("Error in repo layer")
			fmt.Println(err)
		}
		gameStats = append(gameStats, gameStat)
	}
	return gameStats, err
}
