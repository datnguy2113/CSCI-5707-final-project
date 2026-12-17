package division

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)


type Handler struct {
	service DivisionService
}

func NewHandler(service DivisionService) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) GetDivisionByTournamentId(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	tourid, err := strconv.ParseInt(query.Get("tourid"), 10, 64)
	if err != nil {
		fmt.Println("Error in handler layer")
		fmt.Println(err)
	}
	divisions, err := h.service.getDivisionByTournamentId(tourid)
	if err != nil {
		fmt.Println("Error in handler layer")
	}
	body, err := json.Marshal(&divisions)
	if err != nil {
		fmt.Println("Error in handler layer")
		fmt.Println(err);
	}
	w.Write(body)
}