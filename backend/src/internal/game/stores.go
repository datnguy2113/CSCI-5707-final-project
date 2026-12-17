package game

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
)


type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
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

func (r *Repository) getGamesPlayedByTeamIdInTournamentId(tid int64, tourid int64) ([]GameRecord, error) {
	var records []GameRecord;
	rows, err := r.db.Query(context.Background(), `
		SELECT G.gameid, D.day, D.month, D.year, T1.tid, T1.name, S1.score, T2.tid, T2.name, S2.score, G.field, G.referee
		FROM Games G, Teams T1, Teams T2, Stats S1, Stats S2, Dates D
		WHERE G.tourid = ($2) AND
		G.home_team_id = ($1) AND
		G.dateid = D.dateid AND
		S1.tid = ($1) AND
		S2.tid <> ($1) AND
		S1.gameid = G.gameid AND
		S2.gameid = G.gameid AND
		T1.tid = G.home_team_id AND
		T2.tid = G.away_team_id
		UNION ALL
		SELECT G.gameid, D.day, D.month, D.year, T2.tid, T2.name, S2.score, T1.tid, T1.name, S1.score, G.field, G.referee
		FROM Games G, Teams T1, Teams T2, Stats S1, Stats S2, Dates D
		WHERE G.tourid = ($2) AND
		G.away_team_id = ($1) AND
		D.dateid = G.dateid AND
		S1.tid = ($1) AND
		S2.tid <> ($1) AND
		S1.gameid = G.gameid AND
		S2.gameid = G.gameid AND
		T1.tid = G.away_team_id AND
		T2.tid = G.home_team_id
		ORDER BY year, month, day
	`, tid, tourid)
	if err != nil {
		fmt.Println("Error in repo layer")
		fmt.Println(err)
	}
	for rows.Next() {
		var record GameRecord
		err = rows.Scan(
			&record.GameId, 
			&record.Day,
			&record.Month,
			&record.Year,
			&record.HomeTeamId,
			&record.HomeTeamName,
			&record.HomeTeamScore,
			&record.AwayTeamId,
			&record.AwayTeamName,
			&record.AwayTeamScore,
			&record.Field,
			&record.Referee,
		) 		
		if err != nil {
			fmt.Println("Error in repo layer")
			fmt.Println(err)
		}
		records = append(records, record)
	}
	return records, err
}

func (r *Repository) getWinningGamesByTeamIdAndTournamentId(tid int64, tourid int64) ([]GameRecord, error) {
	var records []GameRecord
	// rows, err := r.db.Query(context.Background(), `
	// 	SELECT G.gameid, G.date, T1.name, S1.score, T2.name, S2.score, G.field, G.refereee, TRUE AS is_home
	// 	FROM Games G, Stats S1, Stats S2, Teams T1, Teams T1
	// 	WHERE G.tourid = ($2) AND
	// 	G.home_team_id = ($1)
	// 	S1.gameid = G.gameid AND
	// 	S2.gameid = G.gameid AND
	// 	S1.tid = ($1) AND
	// 	S2.tid <> ($1) AND
	// 	S1.score > S2.score
	// 	UNION
	// 	SELECT G.gameid, G.date, T1.name, S1.score, T2.name, S2.score, G.field, G.refereee FALSE AS is_home
	// 	FROM Games G, Stats S1, Stats S2, Teams T1, Teams T2
	// 	WHERE G.tourid = ($2) AND
	// 	G.away_team_id = ($1)
	// 	S1.gameid = G.gameid AND
	// 	S2.gameid = G.gameid AND
	// 	S1.tid = ($1) AND
	// 	S2.tid <> ($1) AND
	// 	S1.score > S2.score
	// `, tid, tourid)
	// if err != nil {
	// 	fmt.Println("Error in repo layer")
	// 	fmt.Println(err)
	// }
	// for rows.Next() {
	// 	var record GameRecord
	// 	var isHome bool
	// 	err = rows.Scan(
	// 		&record.GameId, 
	// 		&record.Date,
	// 		&record.HomeTeamName,
	// 		&record.HomeTeamScore,
	// 		&record.AwayTeamName,
	// 		&record.AwayTeamScore,
	// 		&record.Field,
	// 		&record.Referee,
	// 		&isHome,
	// 	)
	// 	if !isHome {
	// 		homeTeam := record.AwayTeamName
	// 		homeScore := record.AwayTeamScore
	// 		record.AwayTeamName = record.HomeTeamName
	// 		record.AwayTeamScore = record.HomeTeamScore
	// 		record.HomeTeamName = homeTeam
	// 		record.HomeTeamScore = homeScore
	// 	}
 		
	// 	records = append(records, record)
	// }
	// fmt.Println(len(records))
	return records, nil
} 

func (r *Repository) getGamesByTournamentId(tourid int64) ([]GameRecord, error) {
	var records []GameRecord
	rows, err := r.db.Query(context.Background(), `
		SELECT G.gameid, 
			   D.day,
			   D.month,
			   D.year, 
			   T1.name, 
			   S1.score, 
			   T2.name, 
			   S2.score,
			   G.field, 
			   G.referee, 
			   T1.tid = G.home_team_id AS is_home
		FROM Games G, Teams T1, Teams T2, Stats S1, Stats S2, Dates D
		WHERE G.tourid = ($1) AND 
		G.home_team_id = T1.tid AND
		G.away_team_id = T2.tid AND
		G.dateid = D.dateid AND
		S1.gameid = G.gameid AND
		S2.gameid = G.gameid AND
		S1.tid = T1.tid AND
		S2.tid = T2.tid 
	`, tourid);
	if err != nil {
		fmt.Println("Error in repo layer")
		fmt.Println(err)
	}
	for rows.Next() {
		var record GameRecord
		var isActualHome bool
		err := rows.Scan(
			&record.GameId,
			&record.Day,
			&record.Month,
			&record.Year,
			&record.HomeTeamName,
			&record.HomeTeamScore,
			&record.AwayTeamName,
			&record.AwayTeamScore,
			&record.Field,
			&record.Referee,
			&isActualHome)
		if err != nil {
			fmt.Println("Error in repo layer")
			fmt.Println(err)
		}
		if !isActualHome {
			homeTeam := record.AwayTeamName
			homeScore := record.AwayTeamScore
			record.AwayTeamName = record.HomeTeamName
			record.AwayTeamScore = record.HomeTeamScore
			record.HomeTeamName = homeTeam
			record.HomeTeamScore = homeScore
		}
		records = append(records, record)
	}
	return records, err
}



