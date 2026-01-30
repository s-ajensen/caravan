package main

import (
	"fmt"
	"log"
	"net/http"

	"caravan/internal/game"
	"caravan/internal/match"
	"caravan/internal/room"
	"caravan/internal/web"
)

func main() {
	roomStore := room.NewMemoryStore()
	gameStore := game.NewMemoryStore()
	service := match.NewService(roomStore, gameStore)
	router := web.NewRouter(service)

	addr := ":8080"
	fmt.Printf("Caravan server starting on %s\n", addr)
	log.Fatal(http.ListenAndServe(addr, router))
}
