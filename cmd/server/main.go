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
	hub := match.NewHub()
	service := match.NewServiceWithHub(roomStore, gameStore, hub)
	router := web.NewRouter(service, hub)

	addr := ":8080"
	fmt.Printf("Caravan server starting on %s\n", addr)
	log.Fatal(http.ListenAndServe(addr, router))
}
