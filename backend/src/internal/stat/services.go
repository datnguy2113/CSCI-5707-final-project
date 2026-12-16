package stat

import "fmt"


type StatService interface {
	getStatsByGameId(gameId int64) ([]Stat, error)
	getStatsByTeamId(gameId int64) ([]Stat, error)
	getAvgScoresByTournamentId(id int64) ([]AvgScore, error)
	getScoreByTeamIdAndTournamentId(tid int64, tourid int64) ([]Score, error)
	getStandingByTeamIdInTournamentId(tid int64, tourid int64) (Standing, error)
	getAverageScoreOfDivisionByTournamentId(tourid int64) ([]AvgScoreByDivision, error)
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

func (s *Service) getAverageScoreOfDivisionByTournamentId(tourid int64) ([]AvgScoreByDivision, error) {
	return s.repo.getAverageScoreByDivisionInTournament(tourid)
}

func (s *Service) getStandingByTeamIdInTournamentId(tid int64, tourid int64) (Standing, error) {
	wins, err := s.repo.getNumberOfWinsByTeamIdInTournamentId(tid, tourid)
	if err != nil {
		fmt.Println("Error in service layer")
	}
	numGame, err := s.repo.getNumberOfGamesPlayedByTeamInTournament(tid, tourid)
	if err != nil {
		fmt.Println("Error in service layer")
	}
	return Standing{
		Wins: wins,
		Losses: numGame - wins,
	}, err
}