package handlers

import (
	"caravan/internal/game"
	"caravan/internal/match"
	"caravan/internal/room"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreateHandler_ReturnsCreatedWithRoomCode(t *testing.T) {
	roomStore := room.NewMemoryStore()
	gameStore := game.NewMemoryStore()
	service := match.NewService(roomStore, gameStore)
	handler := &CreateHandler{service: service}
	request := httptest.NewRequest(http.MethodPost, "/match/create", nil)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusCreated, recorder.Code)
	body := recorder.Body.String()
	assert.Contains(t, body, "1")
	assert.Contains(t, body, "Waiting for opponent")
	assert.Contains(t, body, "<!DOCTYPE html>")
}
