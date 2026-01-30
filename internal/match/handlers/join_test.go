package handlers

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

func TestJoinHandler_JoinsRoomAndReturnsOK(t *testing.T) {
	roomStore := room.NewMemoryStore()
	gameStore := game.NewMemoryStore()
	service := match.NewService(roomStore, gameStore)
	code, _ := service.Create("player-alice")
	handler := &JoinHandler{service: service}
	request := httptest.NewRequest(http.MethodPost, "/match/join", strings.NewReader("code="+code))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusOK, recorder.Code)
	joinedRoom, _ := roomStore.Find(code)
	assert.True(t, joinedRoom.HasOpponent())
}
