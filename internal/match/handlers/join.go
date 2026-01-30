package handlers

import (
	"caravan/internal/match"
	"net/http"
)

type JoinHandler struct {
	service *match.Service
}

func NewJoinHandler(service *match.Service) *JoinHandler {
	return &JoinHandler{service: service}
}

func (handler *JoinHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	request.ParseForm()
	code := request.FormValue("code")
	handler.service.Join(code, "player-bob")
	writer.WriteHeader(http.StatusOK)
}
