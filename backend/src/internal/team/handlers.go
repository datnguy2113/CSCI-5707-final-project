package team

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
)

type Handler struct {
	service TeamService
}

func NewHandler(service TeamService) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) GetTeamsByTournamentId(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	tourid, err := strconv.ParseInt(query.Get("tourid"), 10, 64)
	if err != nil {
		fmt.Println("Error in handler")
		fmt.Println(err)
	}
	var teams []Team
	sort := query.Get("sort")
	if sort != "" {
		isBoy := false
		if sort == "boy" {
			isBoy = true
		}
		teams, err = h.service.GetTeamsByGenderAndTournamentId(tourid, isBoy)
		if err != nil {
			fmt.Println("Error in handler")
		}
	} else {
		teams, err = h.service.GetTeamsByTournamentId(tourid)
		if err != nil {
			fmt.Println("Error in handler")
		}
	}
	teamsResponse := TeamsResponse{
		Teams: teams,
	}
	jsonBody, err := json.Marshal(&teamsResponse)
	if err != nil {
		fmt.Println("Error happens handler layer")
		fmt.Println(err)
	}
	w.Write(jsonBody)
}

func (h *Handler) GetTeamById(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("tid"), 10, 64)
	if err != nil {
		fmt.Println("Error in handler")
		fmt.Println(err)
	}
	team, err := h.service.getTeamById(id)
	if err != nil {
		fmt.Println("Error in handler")
	}
	json_team, err := json.Marshal(team)
	if err != nil {
		fmt.Println("Error in handler")
		fmt.Println(err)
	}
	w.Write(json_team)
}

func (h *Handler) CreateTeam(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println("Error in handler:")
		fmt.Println(err)
	}
	var req CreateTeamRequest
	err = json.Unmarshal(body, &req)
	if err != nil {
		fmt.Println("Error in handler:")
		fmt.Println(err)
	}
	id, err := h.service.createTeam(req)
	if err != nil {
		fmt.Println("Error in handler")
	}
	res := CreateTeamResponse{
		Tid: id,
	}
	resBody, err := json.Marshal(res)
	if err != nil {
		fmt.Println("Error in handler")
		fmt.Println(err)
	}
	w.Write(resBody)
}
