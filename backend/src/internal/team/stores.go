package team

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

func (r *Repository) getTeamById(id int64) (Team, error) {
	var team Team
	err := r.db.QueryRow(context.Background(), `
		SELECT *
		FROM Teams T
		WHERE T.tid = ($1)
	`, id).Scan(&team.Tid, &team.Name)
	if err != nil {
		fmt.Println("Error in repo layer: ")
		fmt.Println(err)
	}
	return team, err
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