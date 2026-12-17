package team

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

func (r *Repository) getTeamById(id int64) (Team, error) {
	var team Team
	err := r.db.QueryRow(context.Background(), `
		SELECT *
		FROM Teams T
		WHERE T.tid = ($1)
	`, id).Scan(&team.Tid, &team.Name, &team.IsBoy)
	if err != nil {
		fmt.Println("Error in repo layer: ")
		fmt.Println(err)
	}
	return team, err
}



func (r *Repository) getTeamsByTournamentId(id int64) ([]Team, error) {
	var teams []Team
	rows, err := r.db.Query(context.Background(), `
		SELECT T.tid, T.name, T.is_boy, D.min_age, D.max_age, AVG (S.score) as avg_score
		FROM Teams T, Games G, Stats S, Divisions D
		WHERE G.tourid = ($1) AND
		(T.tid = G.home_team_id OR T.tid = G.away_team_id) AND
		S.tid = T.tid AND
		S.gameid = G.gameid AND
		D.divid = G.divid
		GROUP BY T.tid, T.name, T.is_boy, D.min_age, D.max_age
		ORDER BY avg_score DESC
	`, id)
	if err != nil {
		fmt.Println("Error in repo layer")
		fmt.Println(err)
	}
	for rows.Next() {
		var team Team
		err := rows.Scan(&team.Tid, &team.Name, &team.IsBoy, &team.MinAge, &team.MaxAge, &team.AvgScore)
		if err != nil {
			fmt.Println("Error in repo layer")
			fmt.Println(err)
		}
		teams = append(teams, team)
	}
	return teams, err
}

func (r *Repository) getTeamsByGenderAndTournamentId(id int64, isBoy bool) ([]Team, error) {
	var teams []Team
	rows, err := r.db.Query(context.Background(), `
		SELECT T.tid, T.name, T.is_boy, D.min_age, D.max_age, AVG (S.score) as avg_score
		FROM Teams T, Games G, Stats S, Divisions D
		WHERE G.tourid = ($1) AND
		(T.tid = G.home_team_id OR T.tid = G.away_team_id) AND
		S.tid = T.tid AND
		S.gameid = G.gameid AND
		D.divid = G.divid AND
		T.is_boy = ($2)
		GROUP BY T.tid, T.name, T.is_boy, D.min_age, D.max_age
		ORDER BY avg_score DESC
	`, id, isBoy)
	if err != nil {
		fmt.Println("Error in repo layer")
		fmt.Println(err)
	}
	for rows.Next() {
		var team Team
		err := rows.Scan(&team.Tid, &team.Name, &team.IsBoy, &team.MinAge, &team.MaxAge, &team.AvgScore)
		if err != nil {
			fmt.Println("Error in repo layer")
			fmt.Println(err)
		}
		teams = append(teams, team)
	}
	return teams, err
}


func (r *Repository) createTeam(req CreateTeamRequest) (int64, error) {
	var id int64
	err := r.db.QueryRow(context.Background(), `
		INSERT INTO Teams (name)
		VALUES ($1)
		RETURNING tid
	`, req.Name).Scan(&id)
	if err != nil {
		fmt.Println("Error in repo layer:")
		fmt.Println(err)
	}
	return id, err
}