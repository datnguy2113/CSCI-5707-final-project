package stat


type StatService interface {
	getStatsByGameId(gameId int64) ([]Stat, error)
	getStatsByTeamId(gameId int64) ([]Stat, error)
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