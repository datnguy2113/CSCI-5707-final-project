package user

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service,
	}
}

func (h Handler) GetUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fmt.Println("Error in converting id")
	}
	(*h.service).getUserById(id)
}

func (h Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println("Error create new user")
	}
	var req CreateUserRequest
	err = json.Unmarshal(body, &req)
	if err != nil {
		fmt.Println("Error in parsing json")
	}
	err = (*h.service).createUser(req)
	if err != nil {
		fmt.Println("Error in creating new user")
	}
}
