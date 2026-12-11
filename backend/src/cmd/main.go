package main

import (
	"context"
	"final_project/src/internal/game"
	"final_project/src/internal/middlewares"
	"final_project/src/internal/team"
	"final_project/src/internal/tournament"
	"final_project/src/migrations"
	"fmt"
	"github.com/jackc/pgx/v5"
	"net/http"
	"os"
)

const (
	PORT = 4000
)

func main() {
	conn, err := pgx.Connect(context.Background(), "postgres://datnguyen:@localhost:5432/postgres")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
	}
	_, err = conn.Exec(context.Background(), migrations.Schema)
	if err != nil {
		fmt.Println(err)
		fmt.Println("Error in initialize table")
		os.Exit(1)
	}
	defer conn.Close(context.Background())

	mux := http.NewServeMux()
	// Tournament
	tournamentRepo := tournament.NewRepository(conn)
	tournamentService := tournament.NewService(tournamentRepo)
	tournamentHandler := tournament.NewHandler(tournamentService)

	// Team
	teamRepo := team.NewRepository(conn)
	teamService := team.NewService(teamRepo)
	teamHandler := team.NewHandler(teamService)

	// Game
	gameRepo := game.NewRepository(conn)
	gameService := game.NewService(gameRepo)
	gameHandler := game.NewHandler(gameService)

	mux.HandleFunc("GET /tournament/all", tournamentHandler.GetAllTournaments)
	mux.HandleFunc("POST /tournament", tournamentHandler.CreateTournament)
	mux.HandleFunc("GET /tournament/{tourid}", tournamentHandler.GetTournament)

	mux.HandleFunc("POST /team", teamHandler.CreateTeam)
	mux.HandleFunc("GET /team", teamHandler.GetTeamsByTournamentId)
	mux.HandleFunc("GET /team/{tid}", teamHandler.GetTeamById)

	mux.HandleFunc("GET /game", gameHandler.GetGameRecordsByTournamentId)
	mux.HandleFunc("GET /game/{gameId}", gameHandler.GetGameById)
	mux.HandleFunc("POST /game", gameHandler.CreateGame)

	fmt.Printf("Server listen on port: %d\n", PORT)
	http.ListenAndServe(fmt.Sprintf(":%d", PORT), middlewares.CorsMiddleware(mux))

}
