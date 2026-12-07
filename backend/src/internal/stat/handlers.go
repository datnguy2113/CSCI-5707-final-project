package stat

import "net/http"

type Handler struct {
	Service StatService
}

func NewHandler(service StatService) *Handler {
	return &Handler{
		Service: service,
	}
}


func (h *Handler) getStatsById(w http.ResponseWriter, r *http.Request) {
	
}