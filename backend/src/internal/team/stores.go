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
		SELECT T.tid, T.name, T.is_boy
		FROM Registers R, Teams T
		WHERE R.tid = T.tid AND R.tourid = ($1)
	`, id)
	if err != nil {
		fmt.Println("Error in repo layer")
		fmt.Println(err)
	}
	for rows.Next() {
		var team Team
		err := rows.Scan(&team.Tid, &team.Name, &team.IsBoy)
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