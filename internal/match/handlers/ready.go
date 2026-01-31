package handlers

import (
	"caravan/internal/match"
	"net/http"
	"strconv"
)

type ReadyHandler struct {
	service *match.Service
}

func NewReadyHandler(service *match.Service) *ReadyHandler {
	return &ReadyHandler{service: service}
}

func (handler *ReadyHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	code := request.PathValue("code")
	playerCookie, err := request.Cookie(PlayerCookieName)
	if err != nil {
		http.Error(writer, "missing player cookie", http.StatusUnauthorized)
		return
	}
	playerID := playerCookie.Value
	request.ParseForm()
	cardValues := request.Form["cards"]
	cardIDs := make([]int, len(cardValues))
	for index, value := range cardValues {
		cardIDs[index], _ = strconv.Atoi(value)
	}
	handler.service.SetDeck(code, playerID, cardIDs)
	handler.service.MarkReady(code, playerID)
	renderHTML(writer, "lobby.html", LobbyData{Code: code, Cards: allCards()})
}
