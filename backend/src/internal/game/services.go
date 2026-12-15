package game



type GameService interface {
	getGameById(id int64) (Game, error)
	createGame(req CreateGameRequest) (int64, error)
	getGameRecordsByTournamentId(id int64) ([]GameRecord, error)
	getGamesPlayedByTeamIdInTournamentId(id int64, tourid int64) ([]GameRecord, error)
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

func (s *Service) getGamesPlayedByTeamIdInTournamentId(id int64, tourid int64) ([]GameRecord, error) {
	return s.repo.getGamesPlayedByTeamIdInTournamentId(id, tourid)
}

