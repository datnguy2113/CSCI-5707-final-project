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

func (r *Repository) getTournamentById(id int64) (Tournament, error) {
	var tournament Tournament
	err := r.db.QueryRow(context.Background(), `
		SELECT *
		FROM Tournaments T
		WHERE T.tourid = ($1)
	`, id).Scan(&tournament.Tourid, &tournament.Name)
	if err != nil {
		fmt.Println(err)
	}
	return tournament, err
}

func (r *Repository) getAllTournament() ([]Tournament, error) {
	var tournaments []Tournament
	rows, err := r.db.Query(context.Background(), `
		SELECT *
		FROM Tournaments T
	`)
	if err != nil {
		fmt.Println("Error  happened in repo layer")
		fmt.Println(err)
	}
	for rows.Next() {
		var tournament Tournament
		err := rows.Scan(&tournament.Tourid, &tournament.Name)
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