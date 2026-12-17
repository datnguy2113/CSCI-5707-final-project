package stat

import (
	"cmp"
	"final_project/src/internal/team"
	"fmt"
	"slices"
)

type StatService interface {
	getStatsByGameId(gameId int64) ([]Stat, error)
	getStatsByTeamId(gameId int64) ([]Stat, error)
	getAvgScoresByTournamentId(id int64) ([]AvgScoreByTeam, error)
	getAvgScoreByGenderAndTournamentId(id int64, isBoy bool) ([]AvgScoreByTeam, error)
	getScoreByTeamIdAndTournamentId(tid int64, tourid int64) ([]Score, error)
	getStandingByTeamIdInTournamentId(tid int64, tourid int64) (Standing, error)
	getAverageScoreOfDivisionByTournamentId(tourid int64) ([]AvgScoreByDivision, error)
	getRankByTournamentId(tourid int64) ([]Rank, error)
	getRankByGenderAndTournamentId(tourid int64, isBoy bool) ([]Rank, error)
	getTeamsNumByMonth() ([]TeamsNumByMonth, error)
}

type Service struct {
	repo        *Repository
	teamService team.TeamService
}

func NewService(repo *Repository, teamService team.Service) *Service {
	return &Service{
		repo:        repo,
		teamService: &teamService,
	}
}

func (s *Service) getStatsByGameId(gameId int64) ([]Stat, error) {
	return s.repo.getStatsByGameId(gameId)
}

func (s *Service) getStatsByTeamId(tid int64) ([]Stat, error) {
	return s.repo.getStatsByTeamId(tid)
}

func (s *Service) getAvgScoresByTournamentId(id int64) ([]AvgScoreByTeam, error) {
	return s.repo.getAvgScoreByTournamentId(id)
}

func (s *Service) getScoreByTeamIdAndTournamentId(tid int64, tourid int64) ([]Score, error) {
	return s.repo.getScoreByTeamIdAndTournamentId(tid, tourid)
}

func (s *Service) getAvgScoreByGenderAndTournamentId(id int64, isBoy bool) ([]AvgScoreByTeam, error) {
	return s.repo.getAvgScoreByGenderAndTournamentId(id, isBoy)
}

func (s *Service) getAverageScoreOfDivisionByTournamentId(tourid int64) ([]AvgScoreByDivision, error) {
	return s.repo.getAverageScoreByDivisionInTournament(tourid)
}

func (s *Service) getTeamsNumByMonth() ([]TeamsNumByMonth, error) {
	return s.repo.getTeamsNumByMonth()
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
		Wins:   wins,
		Losses: numGame - wins,
	}, err
}

func (s *Service) getRankByTournamentId(tourid int64) ([]Rank, error) {
	teams, err := s.teamService.GetTeamsByTournamentId(tourid)
	if err != nil {
		fmt.Println("Error in service layer")
	}
	var ranks []Rank
	for _, team := range teams {
		tid := team.Tid
		wins, err := s.repo.getNumberOfWinsByTeamIdInTournamentId(tid, tourid)
		if err != nil {
			fmt.Println("Error in service layer")
		}
		numGame, err := s.repo.getNumberOfGamesPlayedByTeamInTournament(tid, tourid)
		if err != nil {
			fmt.Println("Error in service layer")
		}
		losses := numGame - wins
		winRate := float64(wins) / float64(numGame)
		ranks = append(ranks, Rank{
			Tid:      tid,
			Wins:     int(wins),
			Losses:   int(losses),
			TeamName: team.Name,
			WinRate:  winRate,
			IsBoy:    team.IsBoy,
		})
	}
	slices.SortFunc(ranks, func(a, b Rank) int {
		return cmp.Compare(b.WinRate, a.WinRate)
	})
	return ranks, err
}

func (s *Service) getRankByGenderAndTournamentId(tourid int64, isBoy bool) ([]Rank, error) {
	teams, err := s.teamService.GetTeamsByGenderAndTournamentId(tourid, isBoy)
	if err != nil {
		fmt.Println("Error in service layer")
	}
	var ranks []Rank
	for _, team := range teams {
		tid := team.Tid
		wins, err := s.repo.getNumberOfWinsByTeamIdInTournamentId(tid, tourid)
		if err != nil {
			fmt.Println("Error in service layer")
		}
		numGame, err := s.repo.getNumberOfGamesPlayedByTeamInTournament(tid, tourid)
		if err != nil {
			fmt.Println("Error in service layer")
		}
		losses := numGame - wins
		winRate := float64(wins) / float64(numGame)
		ranks = append(ranks, Rank{
			Tid:      tid,
			Wins:     int(wins),
			Losses:   int(losses),
			TeamName: team.Name,
			WinRate:  winRate,
			IsBoy:    team.IsBoy,
		})
	}
	slices.SortFunc(ranks, func(a, b Rank) int {
		return cmp.Compare(b.WinRate, a.WinRate)
	})
	return ranks, err
}
