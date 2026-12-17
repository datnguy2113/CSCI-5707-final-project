package main

import (
	"context"
	"final_project/src/internal/division"
	"final_project/src/internal/game"
	"final_project/src/internal/middlewares"
	"final_project/src/internal/stat"
	"final_project/src/internal/team"
	"final_project/src/internal/tournament"
	"final_project/src/migrations"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

const (
	PORT = 4000
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file, using system environment variables")
	}
	pool, err := pgxpool.New(context.Background(), os.Getenv("DB_URL"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
	}
	_, err = pool.Exec(context.Background(), migrations.Schema)
	if err != nil {
		fmt.Println(err)
		fmt.Println("Error in initialize table")
		os.Exit(1)
	}
	defer pool.Close()

	mux := http.NewServeMux()
	// Tournament
	tournamentRepo := tournament.NewRepository(pool)
	tournamentService := tournament.NewService(tournamentRepo)
	tournamentHandler := tournament.NewHandler(tournamentService)

	// Team
	teamRepo := team.NewRepository(pool)
	teamService := team.NewService(teamRepo)
	teamHandler := team.NewHandler(teamService)

	// Game
	gameRepo := game.NewRepository(pool)
	gameService := game.NewService(gameRepo)
	gameHandler := game.NewHandler(gameService)

	// Stat
	statRepo := stat.NewRepository(pool)
	statService := stat.NewService(statRepo, *teamService)
	statHandler := stat.NewHandler(statService)

	// division
	divisionRepo := division.NewRepository(pool)
	divisionService := division.NewService(divisionRepo)
	divisionHandler := division.NewHandler(divisionService)

	mux.HandleFunc("GET /tournament/all", tournamentHandler.GetAllTournaments)
	mux.HandleFunc("POST /tournament", tournamentHandler.CreateTournament)
	mux.HandleFunc("GET /tournament/{tourid}", tournamentHandler.GetTournament)
	mux.HandleFunc("GET /tournament/team/{tid}", tournamentHandler.GetTournamentStatsByTeamId)

	mux.HandleFunc("POST /team", teamHandler.CreateTeam)
	mux.HandleFunc("GET /team", teamHandler.GetTeamsByTournamentId)
	mux.HandleFunc("GET /team/{tid}", teamHandler.GetTeamById)

	mux.HandleFunc("GET /game", gameHandler.GetGameRecordsByTournamentId)
	mux.HandleFunc("GET /game/team/{tid}", gameHandler.GetGamesPlayedByTeamIdInTournamentId)
	mux.HandleFunc("GET /game/{gameId}", gameHandler.GetGameById)
	mux.HandleFunc("POST /game", gameHandler.CreateGame)

	mux.HandleFunc("GET /stat/score/avg", statHandler.GetAvgScoresByTournamentId)
	mux.HandleFunc("GET /stat/score", statHandler.GetScoreByTeamIdAndTournamentId)
	mux.HandleFunc("GET /stat/standing", statHandler.GetStandingByTeamIdAndTournamentId)
	mux.HandleFunc("GET /stat/score/avg/division", statHandler.GetAvgScoreOfDivisionByTournamentId)
	mux.HandleFunc("GET /stat/rank", statHandler.GetRankInTournament)
	mux.HandleFunc("GET /stat/teams_num", statHandler.GetTeamsNumByMonth)

	mux.HandleFunc("GET /division", divisionHandler.GetDivisionByTournamentId)

	port := os.Getenv("PORT")
	if port == "" {
		port = "4000"
	}
	fmt.Printf("Server listen on port: %s\n", port)
	http.ListenAndServe(fmt.Sprintf(":%s", port), middlewares.CorsMiddleware(mux))

}
