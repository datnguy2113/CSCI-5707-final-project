package user

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5"
)

type Repository struct {
	db *pgx.Conn
}

func (r *Repository) createUser(req CreateUserRequest) {
	_, err := r.db.Exec(context.Background(), `
		INSERT
		INTO Users ()
	`)
	if err != nil {
		fmt.Println("Error executing the query")
	}
}
