package game

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
)

type Handler struct {
	Service GameService
}

func NewHandler(s GameService) *Handler {
	return &Handler{
		Service: s,
	}
}


func (h *Handler) GetGamesPlayedByTeamIdInTournamentId(w http.ResponseWriter, r *http.Request) {
	tid, err := strconv.ParseInt(r.PathValue("tid"), 10, 64)
	query := r.URL.Query()
	if err != nil {
		fmt.Println("Error in handler layer")
		fmt.Println(err)
		return
	}
	tourid, err := strconv.ParseInt(query.Get("tourid"), 10, 64)
	if err != nil {
		fmt.Println("Error in handler layer")
		fmt.Println(err)
		return
	}
	records, err := h.Service.getGamesPlayedByTeamIdInTournamentId(tid, tourid)
	if err != nil {
		fmt.Println("Error in handler layer")
	}
	response := &GameRecordsResponse{
		GameRecords: records,
	}
	jsonResponse, err := json.Marshal(response)
	if err != nil {
		fmt.Println("Error in handler layer")
		fmt.Println(err)
		return
	}
	w.Write(jsonResponse)
}

func (h *Handler) GetGameRecordsByTournamentId(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	tourid, err := strconv.ParseInt(query.Get("tourid"), 10, 64)
	if err != nil {
		fmt.Println("Error in handler layer")
		fmt.Println(err)
		return
	}
	records, err := h.Service.getGameRecordsByTournamentId(tourid)
	if err != nil {
		fmt.Println("Error in handler layer")
		return
	}
	response := &GameRecordsResponse{
		GameRecords: records,
	}
	jsonResponse, err := json.Marshal(response)
	if err != nil {
		fmt.Println("Error in handler layer")
		return
	}
	w.Write(jsonResponse)
}

func (h *Handler) GetGameById(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("gameId"), 10, 64)
	if err != nil {
		fmt.Println("Error in handler layer")
		fmt.Println(err)
		return
	}
	game, err := h.Service.getGameById(id)
	if err != nil {
		fmt.Println("Error in handler layer")
		return
	}
	jsonGame, err := json.Marshal(game)
	if err != nil {
		fmt.Println("Error in handler layer")
		fmt.Println(err)
		return
	}
	w.Write(jsonGame)
}

func (h *Handler) CreateGame(w http.ResponseWriter, r *http.Request) {
	var createGameRequest CreateGameRequest
	body, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println("Error in handler layer")
		fmt.Println(err)
		return
	}
	err = json.Unmarshal(body, &createGameRequest)
	if err != nil {
		fmt.Println("Error in handler layer")
		fmt.Println(err)
		return
	}
	id, err := h.Service.createGame(createGameRequest)
	if err != nil {
		fmt.Println("Error in handler layer")
		fmt.Println(err)
		return
	}
	response := CreateGameResponse{
		GameId: id,
	}
	jsonResponse, err := json.Marshal(response)
	w.Write(jsonResponse)
}