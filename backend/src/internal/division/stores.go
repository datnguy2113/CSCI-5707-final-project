package division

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

func (r *Repository) getDivisionById(id int64) (Division, error) {
	var division Division
	err := r.db.QueryRow(context.Background(),
	`	SELECT *
		FROM Divisions D
		WHERE D.divid = ($1)
	`,id).Scan(&division.DivId, &division.MinAge, &division.MaxAge)
	if err != nil {
		fmt.Println("Error in repo layer")
		fmt.Println(err)
	}
	return division, err
}

