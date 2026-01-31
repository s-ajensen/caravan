package web

import (
	"caravan/internal/game"
	"caravan/internal/match"
	"caravan/internal/match/handlers"
	"caravan/internal/room"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewRouter_RootReturnsOK(t *testing.T) {
	roomStore := room.NewMemoryStore()
	gameStore := game.NewMemoryStore()
	service := match.NewService(roomStore, gameStore)
	hub := match.NewHub()
	router := NewRouter(service, hub)
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusOK, recorder.Code)
}

func TestNewRouter_WebSocketRouteExists(t *testing.T) {
	roomStore := room.NewMemoryStore()
	gameStore := game.NewMemoryStore()
	service := match.NewService(roomStore, gameStore)
	hub := match.NewHub()
	router := NewRouter(service, hub)
	request := httptest.NewRequest(http.MethodGet, "/match/ABCD/ws", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	assert.NotEqual(t, http.StatusNotFound, recorder.Code)
}

func TestNewRouter_CreateMatchRedirects(t *testing.T) {
	roomStore := room.NewMemoryStore()
	gameStore := game.NewMemoryStore()
	service := match.NewService(roomStore, gameStore)
	hub := match.NewHub()
	router := NewRouter(service, hub)
	request := httptest.NewRequest(http.MethodPost, "/match/create", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusSeeOther, recorder.Code)
}

func TestNewRouter_ReadyMatchReturnsOK(t *testing.T) {
	roomStore := room.NewMemoryStore()
	gameStore := game.NewMemoryStore()
	service := match.NewService(roomStore, gameStore)
	hub := match.NewHub()
	router := NewRouter(service, hub)
	code, _ := service.Create("player-alice")
	service.Join(code, "player-bob")
	body := strings.NewReader("cards=0&cards=1&cards=2&cards=3&cards=4&cards=5&cards=6&cards=7&cards=8&cards=9&cards=10&cards=11&cards=12&cards=13&cards=14&cards=15&cards=16&cards=17&cards=18&cards=19&cards=20&cards=21&cards=22&cards=23&cards=24&cards=25&cards=26&cards=27&cards=28&cards=29")
	request := httptest.NewRequest(http.MethodPost, "/match/"+code+"/ready", body)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: handlers.PlayerCookieName, Value: "player-alice"})
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusOK, recorder.Code)
}

func TestNewRouter_LobbyReturnsOK(t *testing.T) {
	roomStore := room.NewMemoryStore()
	gameStore := game.NewMemoryStore()
	hub := match.NewHub()
	service := match.NewServiceWithHub(roomStore, gameStore, hub)
	router := NewRouter(service, hub)
	code, _ := service.Create("Alice")
	request := httptest.NewRequest(http.MethodGet, "/match/"+code, nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusOK, recorder.Code)
}

func TestNewRouter_CreateFormReturnsOK(t *testing.T) {
	roomStore := room.NewMemoryStore()
	gameStore := game.NewMemoryStore()
	hub := match.NewHub()
	service := match.NewServiceWithHub(roomStore, gameStore, hub)
	router := NewRouter(service, hub)
	request := httptest.NewRequest(http.MethodGet, "/match/create/form", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusOK, recorder.Code)
}

func TestNewRouter_LobbyJoinRedirects(t *testing.T) {
	roomStore := room.NewMemoryStore()
	gameStore := game.NewMemoryStore()
	hub := match.NewHub()
	service := match.NewServiceWithHub(roomStore, gameStore, hub)
	router := NewRouter(service, hub)
	code, _ := service.Create("player-alice")
	body := strings.NewReader("name=Bob")
	request := httptest.NewRequest(http.MethodPost, "/match/"+code+"/join", body)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusSeeOther, recorder.Code)
}
