package handlers

import (
	"net/http"

	"caravan/internal/match"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(request *http.Request) bool { return true },
}

type WSHandler struct {
	hub     *match.Hub
	service *match.Service
}

func NewWSHandler(hub *match.Hub) *WSHandler {
	return &WSHandler{hub: hub}
}

func NewWSHandlerWithService(hub *match.Hub, service *match.Service) *WSHandler {
	return &WSHandler{hub: hub, service: service}
}

func playerIDFromRequest(request *http.Request) string {
	cookie, err := request.Cookie(PlayerCookieName)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func (handler *WSHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	code := request.PathValue("code")
	playerID := playerIDFromRequest(request)
	conn, err := upgrader.Upgrade(writer, request, nil)
	if err != nil {
		return
	}
	handler.hub.Register(code, conn)
	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			break
		}
	}
	handler.hub.Unregister(code, conn)
	if handler.service != nil && playerID != "" {
		handler.service.Leave(code, playerID)
	}
}
