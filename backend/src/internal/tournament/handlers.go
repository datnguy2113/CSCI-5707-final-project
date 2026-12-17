package tournament

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
)

type Handler struct {
	service TournamentService
}

func NewHandler(service TournamentService) *Handler {
	return &Handler{
		service: service,
	}
}

func (h Handler) GetTournamentStatsByTeamId(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("tid"), 10, 64)
	if err != nil {
		fmt.Println("Error in handler layer")
		fmt.Println(err)
	}
	tournamentStats, err := h.service.getTournamentStatByTeamId(id)
	if err != nil {
		fmt.Println("Error in handler layer")
	}
	body, err := json.Marshal(&tournamentStats)
	if err != nil {
		fmt.Println("Error in handler layer")
		fmt.Println(err)
	}
	w.Write(body)
}

func (h Handler) GetAllTournaments(w http.ResponseWriter, r *http.Request) {
	tournaments, err := h.service.getAllTournaments()
	if err != nil {
		fmt.Println("Error in handler layer")
	}
	tournamentResponse := TournamentResponse{
		Tournaments: tournaments,
	}
	response, err := json.Marshal(&tournamentResponse)
	if err != nil {
		fmt.Println("Error in handler layer")
		fmt.Println(err)
	}
	w.Write(response)

}

func (h Handler) GetTournament(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("tourid"), 10, 64)
	if err != nil {
		fmt.Println(err)
		fmt.Println("Error in converting id")
	}
	tournament, err :=  h.service.getTournamentById(id)
	if err != nil {
		fmt.Println("Error in handler:")
		fmt.Println(err)
	}
	json_t, err := json.Marshal(tournament)
	w.Write(json_t)
}

func (h Handler) CreateTournament(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println("Error create new user")
	}
	var req CreateTournamentRequest
	err = json.Unmarshal(body, &req)
	if err != nil {
		fmt.Println("Error in parsing json")
	}
	id, err := h.service.createTournament(req)
	if err != nil {
		fmt.Println("Error in creating new tournament")
	}
	fmt.Println(id)
}