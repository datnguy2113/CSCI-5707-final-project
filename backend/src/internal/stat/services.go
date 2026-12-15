package stat

import "fmt"


type StatService interface {
	getStatsByGameId(gameId int64) ([]Stat, error)
	getStatsByTeamId(gameId int64) ([]Stat, error)
	getAvgScoresByTournamentId(id int64) ([]AvgScore, error)
	getScoreByTeamIdAndTournamentId(tid int64, tourid int64) ([]Score, error)
	getWinLossByTeamIdInTournamentId(tid int64, tourid int64) (WinLoss, error)
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) getStatsByGameId(gameId int64) ([]Stat, error) {
	return s.repo.getStatsByGameId(gameId)
}

func (s *Service) getStatsByTeamId(tid int64) ([]Stat, error) {
	return s.repo.getStatsByTeamId(tid)
}

func (s *Service) getAvgScoresByTournamentId(id int64) ([]AvgScore, error) {
	return s.repo.getAvgScoreByTournamentId(id);
}

func (s *Service) getScoreByTeamIdAndTournamentId(tid int64, tourid int64) ([]Score, error) {
	return s.repo.getScoreByTeamIdAndTournamentId(tid, tourid)
}

func (s *Service) getWinLossByTeamIdInTournamentId(tid int64, tourid int64) (WinLoss, error) {
	wins, err := s.repo.getNumberOfWinsByTeamIdInTournamentId(tid, tourid)
	if err != nil {
		fmt.Println("Error in service layer")
	}
	numGame, err := s.repo.getNumberOfGamesPlayedByTeamInTournament(tid, tourid)
	if err != nil {
		fmt.Println("Error in service layer")
	}
	return WinLoss{
		wins: wins,
		losses: numGame - wins,
	}, err
}