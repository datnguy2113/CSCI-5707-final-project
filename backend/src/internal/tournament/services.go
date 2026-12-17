package tournament

import "fmt"

type TournamentService interface {
	getTournamentByName(name string) error
	getTournamentById(id int64) (Tournament, error)
	createTournament(req CreateTournamentRequest) (int64, error)
	getAllTournaments() ([]Tournament, error)
	getTournamentStatByTeamId(tid int64) ([]TournamentStatForTeam, error) 
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) getAllTournaments() ([]Tournament, error) {
	return s.repo.getAllTournament()
}

func (s *Service) createTournament(req CreateTournamentRequest) (int64, error) {
	id, err := s.repo.createTournament(req)
	if err != nil {
		fmt.Println("Error create new tournament")
	}
	return id, err
}

func (s *Service) getTournamentByName(name string) error {
	return nil
}

func (s *Service) getTournamentById(id int64) (Tournament, error) {
	return s.repo.getTournamentById(id)
}


func (s *Service) getTournamentStatByTeamId(tid int64) ([]TournamentStatForTeam, error) {
	return s.repo.getTournamentsByTeamId(tid)
}