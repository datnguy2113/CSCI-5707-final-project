package tournament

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

func (r *Repository) getTournamentsByTeamId(tid int64) ([]TournamentStatForTeam, error) {
	var tournamentStats []TournamentStatForTeam
	rows, err := r.db.Query(context.Background(), `
		SELECT  T.tourid, 
				T.name, 
				COUNT (*) AS game_played, 
				AVG (S.score) AS avg_score
		FROM Tournaments T, Registers R, Games G, Stats S
		WHERE R.tid = ($1) AND 
		R.tourid = T.tourid AND
		G.tourid = T.tourid AND
		G.gameid = S.gameid AND
		S.tid = ($1)
		GROUP BY T.tourid
	`, tid);
	if err != nil {
		fmt.Println("Error in the repo layer")
		fmt.Println(err)
	}
	for rows.Next() {
		var tournamentStat TournamentStatForTeam
		err = rows.Scan(
			&tournamentStat.Tourid,
			&tournamentStat.Name,
			&tournamentStat.GamesPlayed,
			&tournamentStat.AvgScore,
		)
		if err != nil {
			fmt.Println("Error in the repo layer")
			fmt.Println(err)
		}
		tournamentStats = append(tournamentStats, tournamentStat)
	}
	return tournamentStats, err
}

func (r *Repository) getTournamentById(id int64) (Tournament, error) {
	var tournament Tournament
	err := r.db.QueryRow(context.Background(), `
		SELECT T.tourid, T.name, D.day, D.month, D.year, COUNT (*) AS teams_num
		FROM Tournaments T, Dates D, Registers R
		WHERE T.tourid = ($1) AND T.dateid = D.dateid AND T.tourid = R.tourid
		GROUP BY T.tourid, T.name, D.day, D.month, D.year
	`, id).Scan(&tournament.Tourid, &tournament.Name, &tournament.Day, &tournament.Month, &tournament.Year, &tournament.TeamsNum)
	if err != nil {
		fmt.Println(err)
	}
	return tournament, err
}

func (r *Repository) getAllTournament() ([]Tournament, error) {
	var tournaments []Tournament
	rows, err := r.db.Query(context.Background(), `
		SELECT T.tourid, T.name, D.day, D.month, D.year, COUNT (*) AS teams_num
		FROM Tournaments T, Dates D, Registers R
		WHERE T.dateid = D.dateid AND
		R.tourid = T.tourid
		GROUP BY T.tourid, T.name, D.day, D.month, D.year
	`)
	if err != nil {
		fmt.Println("Error  happened in repo layer")
		fmt.Println(err)
	}
	for rows.Next() {
		var tournament Tournament
		err := rows.Scan(
			&tournament.Tourid, 
			&tournament.Name, 
			&tournament.Day, 
			&tournament.Month, 
			&tournament.Year, 
			&tournament.TeamsNum)
		if err != nil {
			fmt.Println("Error happened in repo layer")
			fmt.Println(err)
		}
		tournaments = append(tournaments, tournament)
	}
	return tournaments, err
}

 
func (r *Repository) createTournament(req CreateTournamentRequest) (int64, error) {
	var newId int64
	err := r.db.QueryRow(context.Background(), `
		INSERT INTO Tournaments (name)
		VALUES ($1)
		RETURNING tourid
	`, req.Name).Scan(&newId)
	if err != nil {
		fmt.Println("Error create new tournament")
	}
	return newId, err
}