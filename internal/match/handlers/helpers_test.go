package handlers

import (
	"caravan/internal/game"
	"caravan/internal/match"
	"caravan/internal/room"
	"net/http"
)

func newTestService() (*match.Service, *room.MemoryStore) {
	roomStore := room.NewMemoryStore()
	gameStore := game.NewMemoryStore()
	service := match.NewService(roomStore, gameStore)
	return service, roomStore
}

func findCookieValue(cookies []*http.Cookie, name string) string {
	for _, cookie := range cookies {
		if cookie.Name == name {
			return cookie.Value
		}
	}
	return ""
}
