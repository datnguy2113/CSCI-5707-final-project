package team

type CreateTeamRequest struct {
	Name string `json:"name"`
}

type CreateTeamResponse struct {
	Tid int64 `json:"tid"`
}

type TeamsResponse struct {
	Teams []Team `json:"teams"`
}
