package team

type TeamService interface {
	getTeamById(id int64) (Team,error)
	createTeam(req CreateTeamRequest) (int64, error)
}


type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) getTeamById(id int64) (Team,error) {
	return s.repo.getTeamById(id)
}

func (s *Service) createTeam(req CreateTeamRequest) (int64, error) {
	return s.repo.createTeam(req)
}

