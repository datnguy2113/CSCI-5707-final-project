package stat

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

type Handler struct {
	Service StatService
}

func NewHandler(service StatService) *Handler {
	return &Handler{
		Service: service,
	}
}

func (h *Handler) GetRankInTournament(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	tourid, err := strconv.ParseInt(query.Get("tourid"), 10, 64)
	if err != nil {
		fmt.Println("Error in handler layer")
		fmt.Println(err)
	}
	ranks, err := h.Service.getRankByTournamentId(tourid)
	if err != nil {
		fmt.Println("Error in handler layer")
	}
	body, err := json.Marshal(&ranks)
	if err != nil {
		fmt.Println("Error in handler layer")
		fmt.Println(err)
	}
	w.Write(body)
}

func (h *Handler) GetAvgScoreOfDivisionByTournamentId(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	tourid, err := strconv.ParseInt(query.Get("tourid"), 10, 64)
	if err != nil {
		fmt.Println("Error in handler layer")
		fmt.Println(err)
	}
	avgScores, err := h.Service.getAverageScoreOfDivisionByTournamentId(tourid)
	if err != nil {
		fmt.Println("Error in handler layer")
	}
	body := &AvgScoreByDivisionResponse{
		AvgScores: avgScores,
	}
	response, err := json.Marshal(&body)
	if err != nil {
		fmt.Println("Error in handler")
		fmt.Println(err)
	}
	w.Write(response)
}


func (h *Handler) GetStandingByTeamIdAndTournamentId(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	tourid, err := strconv.ParseInt(query.Get("tourid"), 10, 64)
	tid, err := strconv.ParseInt(query.Get("tid"), 10, 64)
	if err != nil {
		fmt.Println("Error in handler layer")
		fmt.Println(err)
	}
	standing, err := h.Service.getStandingByTeamIdInTournamentId(tid, tourid)
	if err != nil {
		fmt.Println("Error in handler layer")
	}
	response, err := json.Marshal(&standing)
	if err != nil {
		fmt.Println("Error in handler")
		fmt.Println(err)
	}
	w.Write(response)
}

func (h *Handler) GetScoreByTeamIdAndTournamentId(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	tourid, err := strconv.ParseInt(query.Get("tourid"), 10, 64)
	tid, err := strconv.ParseInt(query.Get("tid"), 10, 64)
	if err != nil {
		fmt.Println("Error in handler layer")
		fmt.Println(err)
		return
	}
	scores, err := h.Service.getScoreByTeamIdAndTournamentId(tid, tourid)
	if err != nil {
		fmt.Println("Error in handler layer")
		return
	}
	response := &ScoresResponse{
		Scores: scores,
	}
	jsonResponse, err := json.Marshal(response)
	if err != nil {
		fmt.Println("Error in handler layer")
		return
	}
	w.Write(jsonResponse)
}

func (h *Handler) GetAvgScoresByTournamentId(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	tourid, err := strconv.ParseInt(query.Get("tourid"), 10, 64)
	if err != nil {
		fmt.Println("Error in handler layer")
		fmt.Println(err)
		return
	}
	avgScores, err := h.Service.getAvgScoresByTournamentId(tourid)
	if err != nil {
		fmt.Println("Error in handler layer")
		return
	}
	response := &AvgScoresByTeamResponse{
		AvgScores: avgScores,
	}
	jsonResponse, err := json.Marshal(response)
	if err != nil {
		fmt.Println("Error in handler layer")
		return
	}
	w.Write(jsonResponse)
}


func (h *Handler) getStatsById(w http.ResponseWriter, r *http.Request) {
	
}