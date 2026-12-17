package team

type TeamService interface {
	getTeamById(id int64) (Team,error)
	createTeam(req CreateTeamRequest) (int64, error)
	GetTeamsByTournamentId(id int64) ([]Team, error)
	GetTeamsByGenderAndTournamentId(tourid int64, isBoy bool) ([]Team, error)
}


type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) GetTeamsByTournamentId(id int64) ([]Team, error) {
	return s.repo.getTeamsByTournamentId(id)
}

func (s *Service) getTeamById(id int64) (Team,error) {
	return s.repo.getTeamById(id)
}

func (s *Service) createTeam(req CreateTeamRequest) (int64, error) {
	return s.repo.createTeam(req)
}

func (s *Service) GetTeamsByGenderAndTournamentId(tourid int64, isBoy bool) ([]Team, error) {
	return s.repo.getTeamsByGenderAndTournamentId(tourid, isBoy)
}

