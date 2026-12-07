package stat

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

func (r *Repository) getStatsByGameId(gameId int64) ([]Stat, error){
	var stats []Stat
	rows, err := r.db.Query(context.Background(), `
		SELECT *
		FROM Stat S
		WHERE S.gameId = ($1)
	`, gameId)
	if err != nil {
		fmt.Println("Error in repo layer")
		fmt.Println(err)
	}
	for rows.Next() {
		var stat Stat
		err := rows.Scan(&stat.GameId, &stat.Tid, &stat.Score)
		if err != nil{
			fmt.Println("Error in repo layer")
			fmt.Println(err)
		}
		stats = append(stats, stat)
	}
	return stats, err
}

func (r *Repository) getStatsByTeamId(teamId int64) ([]Stat, error) {
	var stats []Stat
	rows, err := r.db.Query(context.Background(), `
		SELECT *
		FROM Stats S
		WHERE S.tid = ($1)
	`, teamId)
	if err != nil {
		fmt.Println("Error in repo layer")
		fmt.Println(err)
	}
	for rows.Next() {
		var stat Stat
		err := rows.Scan(&stat.GameId, &stat.Tid, &stat.Score)
		if err != nil {
			fmt.Println("Error in repo layer")
			fmt.Println(err)
		}
		stats = append(stats, stat)
	}
	return stats, err
}