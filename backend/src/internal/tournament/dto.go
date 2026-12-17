package tournament

type CreateTournamentRequest struct {
	Name string `json:"name"`
}

type TournamentResponse struct {
	Tournaments []Tournament `json:"tournaments"`
}
