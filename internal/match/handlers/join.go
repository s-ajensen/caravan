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
	if request.Method == http.MethodGet {
		writer.Header().Set("Content-Type", "text/html; charset=utf-8")
		templates.ExecuteTemplate(writer, "join.html", nil)
		return
	}
	request.ParseForm()
	code := request.FormValue("code")
	handler.service.Join(code, "player-bob")
	writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	templates.ExecuteTemplate(writer, "lobby.html", LobbyData{Code: code})
}
