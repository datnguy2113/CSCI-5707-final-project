package division

type DivisionService interface {
	getDivisionById(id int64)
}

type Service struct {
	repo *Repository
}

func (s *Service) getDivisionById(id int64) (Division, error) {
	return s.repo.getDivisionById(id)
}