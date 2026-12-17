package division

type DivisionService interface {
	getDivisionById(id int64) (Division, error)
	getDivisionByTournamentId(tourid int64) ([]Division, error)
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) getDivisionById(id int64) (Division, error) {
	return s.repo.getDivisionById(id)
}

func (s *Service) getDivisionByTournamentId(tourid int64) ([]Division, error) {
	return s.repo.getDivisionByTournamentId(tourid)
}
