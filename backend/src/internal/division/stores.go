package division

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

func (r *Repository) getDivisionByTournamentId(tourid int64) ([]Division, error) {
	var divisions []Division
	rows, err := r.db.Query(context.Background(), `
		SELECT DISTINCT D.divid, D.min_age, D.max_age
		FROM Games G, Divisions D
		WHERE G.tourid = ($1) AND
		G.divid = D.divid
		ORDER BY min_age
	`, tourid)
	if err != nil {
		fmt.Println("Error in repo layer")
		fmt.Println(err)
	}
	for rows.Next() {
		var division Division
		err := rows.Scan(&division.DivId, &division.MinAge, &division.MaxAge)
		if err != nil {
			fmt.Println("Error in repo layer")
			fmt.Println(err)
		}
		divisions = append(divisions, division)
	}
	return divisions, err

}

func (r *Repository) getDivisionById(id int64) (Division, error) {
	var division Division
	err := r.db.QueryRow(context.Background(),
		`	SELECT *
		FROM Divisions D
		WHERE D.divid = ($1)
	`, id).Scan(&division.DivId, &division.MinAge, &division.MaxAge)
	if err != nil {
		fmt.Println("Error in repo layer")
		fmt.Println(err)
	}
	return division, err
}
