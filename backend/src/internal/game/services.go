package game

import "fmt"


type GameService interface {
	getGameById(id int64) (Game, error)
	createGame(req CreateGameRequest) (int64, error)
	getGameRecordsByTeamId(id int64) ([]GameRecord, error)
	getGameRecordsByTournamentId(id int64) ([]GameRecord, error)
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) getGameById(id int64) (Game, error) {
	return s.repo.getGameById(id)
}

func (s *Service) createGame(req CreateGameRequest) (int64, error) {
	return s.repo.createGame(req)
}

func (s *Service) getGameRecordsByTournamentId(id int64) ([]GameRecord, error) {
	return s.repo.getGamesByTournamentId(id)
}

func (s *Service) getGameRecordsByTeamId(id int64) ([]GameRecord, error) {
	stats, err := s.repo.getGameStatsByTeamId(id)
	records := map[int64]*GameRecord{}
	gameRecords := []GameRecord{}
	if err != nil {
		fmt.Println("Error in service layer")
	}
	for _, stat := range stats {
		gameId := stat.GameId
		_, ok := records[gameId]
		if !ok {
			records[gameId] = &GameRecord{
				GameId: gameId,
				Date: stat.Date,
				Field: stat.Field,
				Referee: stat.Referee,
			}
		}
		if stat.IsHome {
			records[gameId].HomeTeamName = stat.TeamName
			records[gameId].HomeTeamScore = stat.Score
		} else {
			records[gameId].AwayTeamName = stat.TeamName
			records[gameId].AwayTeamScore = stat.Score
		}
	}
	for _, record := range records {
		gameRecords = append(gameRecords, *record)
	}
	return gameRecords, err
}