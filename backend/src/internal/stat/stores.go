package stat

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

func (r *Repository) getTeamsNumByMonth() ([]TeamsNumByMonth,error) {
	var teamsNum []TeamsNumByMonth
	rows, err := r.db.Query(context.Background(), `
		SELECT D.month, COUNT (DISTINCT S.tid) as teams_num
		FROM Games G, Dates D, Stats S
		WHERE G.dateid = D.dateid AND
		G.gameid = S.gameid
		GROUP BY D.month
	`)
	for rows.Next() {
		var num TeamsNumByMonth
		err = rows.Scan(&num.Month, &num.TeamsNum)
		if err != nil {
			fmt.Println("Error in repo layer")
			fmt.Println(err)
		}
		teamsNum = append(teamsNum, num)
	}
	return teamsNum, err
} 

func (r *Repository) getAverageScoreByDivisionInTournament(tourid int64) ([]AvgScoreByDivision, error) {
	var avgScores []AvgScoreByDivision
	rows, err := r.db.Query(context.Background(), `
		SELECT D.divid, D.min_age, D.max_age, AVG (S.score) as avg_score
		FROM Games G, Stats S, Divisions D
		WHERE G.tourid = ($1) AND
		S.gameid = G.gameid AND
		G.divid = D.divid
		GROUP BY D.divid
		ORDER BY D.min_age
	`, tourid);
	for rows.Next() {
		var avgScore AvgScoreByDivision
		err = rows.Scan(&avgScore.DivId, &avgScore.MinAge, &avgScore.MaxAge, &avgScore.AvgScore)
		if err != nil {
			fmt.Println("Error in repo layer")
			fmt.Println(err)
		}
		avgScores = append(avgScores, avgScore)
	}
	return avgScores, err
}

func (r *Repository) getNumberOfGamesPlayedByTeamInTournament(tid int64, tourid int64)(int64, error) {
	var count int64
	err := r.db.QueryRow(context.Background(), `
		SELECT COUNT (*)
		FROM Games G
		WHERE G.tourid = ($2) AND
		(G.home_team_id = ($1) OR G.away_team_id = ($1))
	`, tid, tourid).Scan(&count)
	if err != nil {
		fmt.Println("Error in repo layer")
		fmt.Println(err)
	}
	return count, err
}

func (r *Repository) getNumberOfWinsByTeamIdInTournamentId(id int64, tourid int64) (int64, error) {
	var count int64
	err := r.db.QueryRow(context.Background(), `
		SELECT COUNT (*)
		FROM Games G, Stats S1, Stats S2
		WHERE G.tourid = ($2) AND
		S1.gameid = G.gameid AND
		S2.gameid = G.gameid AND
		S1.tid = ($1) AND
		S2.tid <> ($1) AND
		S1.score > S2.score
	`, id, tourid).Scan(&count)
	if err != nil {
		fmt.Println("Error in the repo layer")
		fmt.Println(err)
	}
	return count, err
}

func (r *Repository) getAvgScoreByTeamId(id int64) (float64, error) {
	var avgScore float64
	err := r.db.QueryRow(context.Background(), `
		SELECT AVG (S.score)
		FROM Stat S
		WHERE S.tid = ($1)
	`, id).Scan(&avgScore);
	if err != nil {
		fmt.Println("Error in repo layer")
		fmt.Println(err)
	}
	return avgScore, err
}


func (r *Repository) getScoreByTeamIdAndTournamentId(tid int64, tourid int64) ([]Score, error){
	var scores []Score
	rows, err := r.db.Query(context.Background(), `
		SELECT T.tid, T.name, S.score
		FROM Stats S, Games G, Teams T, Dates D
		WHERE S.tid = ($1) AND
		G.tourid = ($2) AND
		G.dateid = D.dateid AND
		S.gameid = G.gameid AND
		T.tid = ($1)
		ORDER BY D.year, D.month, D.day
	`, tid, tourid)
	if err != nil {
		fmt.Println("Error in repo layer")
		fmt.Println(err)
	}
	for rows.Next() {
		var score Score
		err = rows.Scan(&score.Tid, &score.Name, &score.Score)
		if err != nil {
			fmt.Println("Error in repo layer")
			fmt.Println(err)
		}
		scores = append(scores, score)
	}
	return scores, err
}

func (r *Repository) getAvgScoreByGenderAndTournamentId(id int64, isBoy bool) ([]AvgScoreByTeam, error) {
	var avgScores []AvgScoreByTeam
	rows, err := r.db.Query(context.Background(), `
		SELECT T.tid, T.name, T.is_boy, AVG (S.score) AS avg_score
		FROM Stats S, Teams T, Games G, Registers R
		WHERE G.tourid = ($1) AND
		R.tourid = ($1) AND
		R.tid = T.tid AND
		(G.home_team_id = T.tid OR G.away_team_id = T.tid) AND
		G.gameid = S.gameid AND
		S.tid = T.tid AND
		T.is_boy = ($2) AND
		S.score > -1
		GROUP BY T.tid
		ORDER BY avg_score DESC
	`, id, isBoy)
	if err != nil {
		fmt.Println("Error in repo layer")
		fmt.Println(err)
	}
	for rows.Next() {
		var avgScore AvgScoreByTeam
		err := rows.Scan(&avgScore.Tid, &avgScore.Name, &avgScore.IsBoy, &avgScore.AvgScore)
		if err != nil {
			fmt.Println("Error in repo layer")
			fmt.Println(err)
		}
		avgScores = append(avgScores, avgScore)
	}
	return avgScores, err
}


func (r *Repository) getAvgScoreByTournamentId(id int64) ([]AvgScoreByTeam, error) {
	var avgScores []AvgScoreByTeam
	rows, err := r.db.Query(context.Background(), `
		SELECT T.tid, T.name, T.is_boy, AVG (S.score) AS avg_score
		FROM Stats S, Teams T, Games G, Registers R
		WHERE G.tourid = ($1) AND
		R.tourid = ($1) AND
		R.tid = T.tid AND
		(G.home_team_id = T.tid OR G.away_team_id = T.tid) AND
		G.gameid = S.gameid AND
		S.tid = T.tid AND
		S.score > -1
		GROUP BY T.tid
		ORDER BY avg_score DESC
	`, id)
	if err != nil {
		fmt.Println("Error in repo layer")
		fmt.Println(err)
	}
	for rows.Next() {
		var avgScore AvgScoreByTeam
		err := rows.Scan(&avgScore.Tid, &avgScore.Name, &avgScore.IsBoy, &avgScore.AvgScore)
		if err != nil {
			fmt.Println("Error in repo layer")
			fmt.Println(err)
		}
		avgScores = append(avgScores, avgScore)
	}
	return avgScores, err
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