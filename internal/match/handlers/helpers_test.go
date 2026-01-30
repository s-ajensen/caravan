package handlers

import (
	"caravan/internal/game"
	"caravan/internal/match"
	"caravan/internal/room"
)

func newTestService() (*match.Service, *room.MemoryStore) {
	roomStore := room.NewMemoryStore()
	gameStore := game.NewMemoryStore()
	service := match.NewService(roomStore, gameStore)
	return service, roomStore
}
