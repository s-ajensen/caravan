package handlers

import (
	"caravan/internal/match"
	"net/http"
)

type LobbyJoinHandler struct {
	service *match.Service
}

func NewLobbyJoinHandler(service *match.Service) *LobbyJoinHandler {
	return &LobbyJoinHandler{service: service}
}

func (handler *LobbyJoinHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	code := request.PathValue("code")
	request.ParseForm()
	name := request.FormValue("name")
	handler.service.Join(code, name)
	setPlayerCookie(writer, name)
	http.Redirect(writer, request, "/match/"+code, http.StatusSeeOther)
}
