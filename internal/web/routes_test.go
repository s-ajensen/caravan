package web

import (
	"caravan/internal/game"
	"caravan/internal/match"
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
	router := NewRouter(service)
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusOK, recorder.Code)
}

func TestNewRouter_CreateMatchReturnsCreated(t *testing.T) {
	roomStore := room.NewMemoryStore()
	gameStore := game.NewMemoryStore()
	service := match.NewService(roomStore, gameStore)
	router := NewRouter(service)
	request := httptest.NewRequest(http.MethodPost, "/match/create", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusCreated, recorder.Code)
}

func TestNewRouter_JoinMatchReturnsOK(t *testing.T) {
	roomStore := room.NewMemoryStore()
	gameStore := game.NewMemoryStore()
	service := match.NewService(roomStore, gameStore)
	router := NewRouter(service)
	code, _ := service.Create("player-alice")
	body := strings.NewReader("code=" + code)
	request := httptest.NewRequest(http.MethodPost, "/match/join", body)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.NotContains(t, recorder.Body.String(), "Create Match")
}
