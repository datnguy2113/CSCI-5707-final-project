package stat


type StatService interface {
	getStatsByGameId(gameId int64) ([]Stat, error)
	getStatsByTeamId(gameId int64) ([]Stat, error)
	getAvgScoresByTournamentId(id int64) ([]AvgScore, error)
	getScoreByTeamIdAndTournamentId(tid int64, tourid int64) ([]Score, error)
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